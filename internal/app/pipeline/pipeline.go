package pipeline

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	appscript "github.com/Galdoba/lazyam3/internal/app/script"
	"github.com/Galdoba/lazyam3/internal/domain/ingest"
	"github.com/Galdoba/lazyam3/internal/domain/metadata"
	"github.com/Galdoba/lazyam3/internal/domain/script"
	"github.com/Galdoba/lazyam3/internal/infra/fso"
	"github.com/Galdoba/lazyam3/internal/infra/logging"
	metadatainfra "github.com/Galdoba/lazyam3/internal/infra/metadata"
	"github.com/Galdoba/lazyam3/internal/infra/persistence/jsonstore"
	"github.com/Galdoba/lazyam3/internal/platform"
)

const (
	// defaultPollInterval is used when Options.PollInterval is not set.
	defaultPollInterval = 1 * time.Second
)

// Pipeline orchestrates the media processing workflow.
type Pipeline struct {
	logger     Logger
	status     StatusWriter
	in         ingest.Organizer
	md         metadata.ProductRepository
	rd         script.Renderer
	hardsubTag string
	harsub     script.HarsubConfig

	sourceDir            string
	destination          string
	execPaths            map[string]string
	dryRun               bool
	externalFfmpegBinary string
	interlaceThreshold   float64
	pollInterval         time.Duration
	dormancyPeriod       time.Duration
	events               chan PipelineEvent

	pathBuilder platform.PathBuilder

	statusPath string

	store      *jsonstore.Store
	errorStore *jsonstore.Store
}

// NewPipeline creates a new Pipeline instance.
func NewPipeline(opts Options) *Pipeline {
	pollInterval := opts.PollInterval
	if pollInterval <= 0 {
		pollInterval = defaultPollInterval
	}
	statusPath := toSlash(opts.CFG.Storage.StatusPath)
	pb := opts.PathBuilder
	if pb.IsEmpty() {
		pb = platform.NewPathBuilder(opts.Destination)
	}
	return &Pipeline{
		logger:               opts.Logger,
		status:               opts.Status,
		in:                   opts.Ingest,
		md:                   opts.Metadata,
		rd:                   opts.Renderer,
		hardsubTag:           opts.HardsubTag,
		harsub:               opts.Harsub,
		externalFfmpegBinary: opts.ExternalFfmpegBinary,
		interlaceThreshold:   opts.InterlaceScoreThreshold,
		pollInterval:         pollInterval,
		dormancyPeriod:       opts.DormancyPeriod,

		sourceDir:   opts.SourceDir,
		destination: opts.Destination,
		execPaths:   opts.ExecutorPaths,
		dryRun:      opts.DryRun,
		events:      opts.Events,
		pathBuilder: pb,
		statusPath:  statusPath,
		store:       opts.Store,
		errorStore:  opts.ErrorStore,
	}
}

// Run executes the pipeline loop until the context is cancelled.
// Totals are aggregated across all scan passes.
func (p *Pipeline) Run(ctx context.Context) (RunOutput, error) {
	var total RunOutput
	ticker := time.NewTicker(p.pollInterval)
	defer ticker.Stop()
	p.logger.Info("pipeline loop started", "poll_interval", p.pollInterval)
	for {
		select {
		case <-ctx.Done():
			p.logger.Info("pipeline stopped", "error", ctx.Err())
			return total, ctx.Err()
		default:
		}

		if repo, ok := p.md.(*metadatainfra.Repository); ok {
			if changed, err := repo.Reload(); err == nil && changed {
				p.logger.Info("metadata reloaded")
			} else if err != nil {
				p.logger.Warn("metadata reload failed", "error", err)
			}
		}

		out, err := p.RunOnce(ctx)
		if err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				// keep the units of the interrupted pass in the totals
				total.Processed += out.Processed
				total.Failed += out.Failed
				return total, err
			}
			p.logger.Warn("scan failed", "error", err)
		}
		total.Processed += out.Processed
		total.Failed += out.Failed
		if p.statusPath != "" {
			p.writeStatus(total)
		}

		if p.dormancyPeriod > 0 {
			deadline := time.Now().Add(p.dormancyPeriod)
			for {
				if err := ctx.Err(); err != nil {
					total.Processed += out.Processed
					total.Failed += out.Failed
					return total, err
				}
				remaining := time.Until(deadline)
				if remaining <= 0 {
					break
				}
				if p.status != nil {
					h, m, s := int(remaining/time.Hour), int((remaining%time.Hour)/time.Minute), int((remaining%time.Minute)/time.Second)
					p.status.Write(fmt.Sprintf("dormant: %02d:%02d:%02d", h, m, s))
				}
				time.Sleep(time.Second)
			}
		} else {
			select {
			case <-ctx.Done():
				return total, ctx.Err()
			case <-ticker.C:
			}
		}
	}
}

// RunOnce performs a single scan pass: scan → ingest → metadata → script
// build → render. Per-unit failures are counted and emitted as events, not
// returned; the error return covers scan failure and context cancellation.
func (p *Pipeline) RunOnce(ctx context.Context) (RunOutput, error) {
	var out RunOutput
	if err := ctx.Err(); err != nil {
		return out, err
	}

	p.logger.Debug("scan")
	if p.status != nil {
		p.status.Write("scanning...")
	}
	log, ok := p.logger.(*logging.Logger)
	opts := fso.DefaultOptions()
	if ok {
		opts.Logger = log
	}
	snap, err := fso.Scan(p.sourceDir, opts)
	if err != nil {
		return out, fmt.Errorf("scan %q: %w", p.sourceDir, err)
	}
	dirs := snap.TopDirsAllFilesWritable()
	p.logger.Debug("dirs found", "count", len(dirs))

	metaDir := p.pathBuilder.Canonical("metadata")
	matches := make([]doneMatch, 0)
	for _, d := range dirs {
		if len(snap.FilesIn(d.Path)) > 0 {
			continue
		}
		donePath, payload, ok := p.findDoneFile(metaDir, d.Path)
		if ok {
			snap.SanitizeablePaths = append(snap.SanitizeablePaths, d.Path)
			matches = append(matches, doneMatch{sourceDir: d.Path, donePath: donePath, payload: payload})
		}
	}
	abort := p.captureProcessingHistory(matches)
	if abort {
		matches = []doneMatch{}
		snap.SanitizeablePaths = []string{}
	}
	p.commitMarkers(snap, matches, metaDir)

	for _, d := range dirs {
		if err := ctx.Err(); err != nil {
			return out, err
		}
		if len(snap.FilesIn(d.Path)) == 0 {
			continue
		}
		if p.status != nil {
			p.status.Write("processing: " + filepath.Base(d.Path))
		}
		p.logger.Debug("unit loop entry", "dir", d.Path, "files", len(snap.FilesIn(d.Path)))
		initialFiles := make([]string, 0, len(snap.FilesIn(d.Path)))
		for _, f := range snap.FilesIn(d.Path) {
			initialFiles = append(initialFiles, f.Path)
		}
		if err := p.processUnit(ctx, d.Path, initialFiles); err != nil {
			p.logger.Debug("unit failed", "dir", d.Path, "error", err)
			out.Failed++
			continue
		}
		p.logger.Debug("unit processed", "dir", d.Path)
		out.Processed++
	}

	p.emit(EventScanDone, 0, nil)
	if p.status != nil {
		p.status.Write("scan complete")
	}
	p.writeStatus(out)
	return out, nil
}

// commitMarkers finalizes the executed units: it removes the consumed source
// directories, then removes the .done marker and the error sidecar of every
// committed match. An aborted transaction has nothing to commit, so both the
// markers and the sidecars stay for the next pass.
func (p *Pipeline) commitMarkers(snap *fso.Snapshot, matches []doneMatch, metaDir string) {
	if len(snap.SanitizeablePaths) == 0 {
		return
	}
	if err := snap.Sanitize(); err != nil {
		p.logger.Warn("sanitize failed", "error", err)
		return
	}
	p.logger.Debug("sanitized empty dirs", "count", len(snap.SanitizeablePaths))
	for _, m := range matches {
		if err := os.Remove(m.donePath); err != nil && !errors.Is(err, os.ErrNotExist) {
			p.logger.Warn("remove done file failed", "path", m.donePath, "error", err)
		}
		sn, _ := m.payload["script_name"].(string)
		sidecar := filepath.Join(metaDir, sn+".err")
		if err := os.Remove(sidecar); err != nil && !errors.Is(err, os.ErrNotExist) {
			p.logger.Warn("remove sidecar failed", "path", sidecar, "error", err)
		}
	}
}

// captureProcessingHistory stores processing history to the store.
// Returns true if the transaction aborted (store failed).
func (p *Pipeline) captureProcessingHistory(matches []doneMatch) bool {
	if len(matches) == 0 || p.store == nil {
		return false
	}
	abort := false
	for _, m := range matches {
		payload := m.payload
		sn, _ := payload["script_name"].(string)
		key := "script_" + sn
		p.logger.Info("script executed", "name", sn+".sh") // TODO: need to refine logic of getting/passing script name
		if err := p.store.Set(key, payload); err != nil {
			p.logger.Warn("store set failed, aborting transaction", "key", key, "error", err)
			abort = true
			break
		}
		if p.logger != nil {
			p.logger.Debug("processing history stored", "key", key)
		}
		if p.errorStore != nil {
			errText, found := p.readErrorSidecar(sn, p.pathBuilder.Canonical("metadata"))
			if found {
				entry := map[string]any{
					"script_name": sn,
					"source_dir":  payload["source_dir"],
					"error_text":  errText,
					"timestamp":   time.Now().UTC().Format(time.RFC3339),
				}
				if err := p.errorStore.Set("errors", entry); err != nil {
					p.logger.Warn("error store set failed, aborting transaction", "key", "errors", "error", err)
					abort = true
					break
				}
			} else if p.logger != nil {
				p.logger.Debug("no error sidecar, error store entry skipped", "key", key)
			}
		}
	}
	return abort
}

// readErrorSidecar reads the <script_name>.err sidecar from metadataDir.
// The second return value reports whether the sidecar exists; a missing
// sidecar means the render produced no error log, so no entry is recorded.
func (p *Pipeline) readErrorSidecar(scriptName, metadataDir string) (string, bool) {
	sidecar := filepath.Join(metadataDir, scriptName+".err")
	data, err := os.ReadFile(sidecar)
	if errors.Is(err, os.ErrNotExist) {
		return "", false
	}
	if err != nil {
		p.logger.Warn("error sidecar read failed", "path", sidecar, "error", err)
		return "", true
	}
	return string(data), true
}

// processUnit runs the full chain for one media unit directory.
func (p *Pipeline) processUnit(ctx context.Context, dir string, initialFiles []string) error {
	p.logger.Debug("processing", "dir", dir)
	unit, err := p.in.Ingest(ctx, dir)
	if err != nil {
		p.emit(EventUnitFailed, 0, err)
		return err
	}
	p.logger.Debug("ingest complete", "unit_id", unit.ID, "streams", len(unit.Streams))
	if unit.Synthetic {
		p.logger.Warn("file names did not agree on one product identity, unit is unidentified",
			"dir", dir, "unit_id", unit.ID)
	}
	prod, err := p.md.FindByID(unit.ID)
	if err != nil {
		p.logger.Debug("metadata lookup failed", "unit_id", unit.ID, "error", err)
		p.logger.Warn("metadata lookup failed, using fallback naming",
			"id", unit.ID, "dir", dir, "error", err)
		prod = fallbackProduct(filepath.Base(dir), unit.ID)
	} else if prod == nil {
		p.logger.Debug("metadata not found", "unit_id", unit.ID)
		p.logger.Warn("metadata not found, using fallback naming",
			"id", unit.ID, "dir", dir, "fallback_base", filepath.Base(dir))
		prod = fallbackProduct(filepath.Base(dir), unit.ID)
	}
	if p.dryRun {
		p.logger.Debug("dry run: script build skipped", "id", unit.ID)
		p.emit(EventUnitDone, unit.ID, nil)
		return nil
	}
	deinterlace := script.ShouldDeinterlace(unit.Interlace, p.interlaceThreshold)
	cfg, err := buildScriptConfig(unit, *prod, p.destination, p.execPaths, p.hardsubTag, p.externalFfmpegBinary, p.harsub, p.interlaceThreshold)
	if err != nil {
		p.emit(EventUnitFailed, unit.ID, err)
		return err
	}
	p.logger.Debug("script config built", "unit_id", unit.ID, "predictions", len(cfg.Predictions))
	// Move source files to OUTPUT directory (same place where scripts land).
	if err := p.prepareFiles(dir, cfg.CallNames, p.destination); err != nil {
		p.emit(EventUnitFailed, unit.ID, fmt.Errorf("prepare files: %w", err))
		return err
	}
	// Build and write the script.
	buildLogger, ok := p.logger.(*logging.Logger)
	if !ok {
		buildLogger = nil
	}
	if err := appscript.Build(buildLogger, ctx, cfg, p.rd); err != nil {
		p.emit(EventUnitFailed, unit.ID, err)
		return err
	}
	// Write processing artifact after successful script build, before execution.
	scriptName := filepath.Base(cfg.Destination)
	scriptName = strings.TrimSuffix(scriptName, filepath.Ext(cfg.Destination))
	metaDir := p.pathBuilder.Canonical("metadata")
	if err := os.MkdirAll(metaDir, 0o755); err == nil {
		processingPath := p.pathBuilder.Canonical("metadata", scriptName+".processing")
		productName := filepath.Base(dir)
		if prod.Title != "" {
			productName = prod.Title
		} else if prod.SeriesTitle != "" {
			productName = prod.SeriesTitle
		}
		now := time.Now().UTC()
		rfc := now.Format(time.RFC3339)
		createdAt := rfc[:len(rfc)-1] + fmt.Sprintf(".%03dZ", now.Nanosecond()/1000000)
		createdFiles := make([]string, 0, len(cfg.Predictions))
		for _, pred := range cfg.Predictions {
			createdFiles = append(createdFiles, pred.Path)
		}
		payload := map[string]any{
			"source_dir":          dir,
			"unit_id":             unit.ID,
			"script_name":         scriptName,
			"product_name":        productName,
			"created_at":          createdAt,
			"initial_files":       initialFiles,
			"created_files":       createdFiles,
			"interlace_file":      unit.Interlace.File,
			"interlace_score":     unit.Interlace.Score,
			"interlace_decided":   unit.Interlace.Decided,
			"interlace_total":     unit.Interlace.Total,
			"interlace_reason":    unit.Interlace.Reason,
			"deinterlace_applied": deinterlace,
		}
		payloadBytes, err := json.Marshal(payload)
		if err != nil {
			if p.logger != nil {
				p.logger.Warn("processing artifact marshal failed", "error", err)
			}
		} else if err := os.WriteFile(processingPath, payloadBytes, 0o644); err != nil {
			if p.logger != nil {
				p.logger.Warn("processing artifact write failed", "path", processingPath, "error", err)
			}
		}
	}
	p.emit(EventUnitDone, unit.ID, nil)
	return nil
}

// prepareFiles moves each file from the source unit directory to the
// BUFFER directory under its call name. Files that are not in Filenames
// (e.g. already-renamed sidecars) are skipped.
func (p *Pipeline) prepareFiles(sourceDir string, callNames map[string]string, bufferDir string) error {
	if bufferDir == "" {
		return fmt.Errorf("prepare files: buffer directory is required")
	}
	if err := os.MkdirAll(bufferDir, 0o755); err != nil {
		return fmt.Errorf("create buffer dir %q: %w", bufferDir, err)
	}
	for orig, call := range callNames {
		src := filepath.Join(sourceDir, orig)
		dst := filepath.Join(bufferDir, call)
		if err := os.Rename(src, dst); err != nil {
			return fmt.Errorf("move %q → %q: %w", src, dst, err)
		}
	}
	if p.logger != nil {
		p.logger.Debug("files prepared", "count", len(callNames))
	}
	return nil
}

// doneMatch pairs a source dir path with its consumed .done artifact and payload.
type doneMatch struct {
	sourceDir string
	donePath  string
	payload   map[string]any
}

// findDoneFile scans metaDir for .done files and returns the path of the
// one whose JSON source_dir matches sourceDir exactly, along with the parsed
// payload.
func (p *Pipeline) findDoneFile(metaDir, sourceDir string) (string, map[string]any, bool) {
	entries, err := os.ReadDir(metaDir)
	if err != nil {
		return "", nil, false
	}
	if p.logger != nil {
		p.logger.Debug("find done file entries scanned", "dir", metaDir, "count", len(entries))
	}
	for _, e := range entries {
		if filepath.Ext(e.Name()) != ".done" {
			continue
		}
		donePath := p.pathBuilder.Canonical("metadata", e.Name())
		data, err := os.ReadFile(donePath)
		if err != nil {
			continue
		}
		payload := map[string]any{}
		if err := json.Unmarshal(data, &payload); err != nil {
			if p.logger != nil {
				p.logger.Warn("done file parse failed", "path", donePath, "error", err)
			}
			continue
		}
		sd, _ := payload["source_dir"].(string)
		if sd == sourceDir {
			if p.logger != nil {
				p.logger.Debug("find done file match found", "path", donePath)
			}
			return donePath, payload, true
		}
	}
	return "", nil, false
}

func (p *Pipeline) emit(t EventType, id int64, err error) {
	if p.events != nil {
		p.events <- PipelineEvent{Type: t, ID: id, Error: err}
	}
}

// fallbackProduct creates a minimal Product from the source directory basename.
// It treats the unit as a movie (no season/episode numbers).
func fallbackProduct(seriesTitle string, unitID int64) *metadata.Product {
	return &metadata.Product{
		SeriesTitle: seriesTitle,
		Kind:        metadata.KindMovie,
		ID:          unitID,
	}
}

// StatusReport is the JSON structure written to status.json after each loop.
type StatusReport struct {
	Processed int    `json:"processed"`
	Failed    int    `json:"failed"`
	Status    string `json:"status"`
}

// writeStatus persists the current processing totals to status.json.
func (p *Pipeline) writeStatus(out RunOutput) {
	if p.statusPath == "" {
		return
	}
	report := StatusReport{
		Processed: out.Processed,
		Failed:    out.Failed,
		Status:    "ok",
	}
	raw, err := json.Marshal(report)
	if err != nil {
		if p.logger != nil {
			p.logger.Warn("status marshal failed", "error", err)
		}
		return
	}
	if err := os.MkdirAll(filepath.Dir(p.statusPath), 0o755); err != nil {
		if p.logger != nil {
			p.logger.Warn("status dir create failed", "path", p.statusPath, "error", err)
		}
		return
	}
	if err := os.WriteFile(p.statusPath, raw, 0o644); err != nil {
		if p.logger != nil {
			p.logger.Warn("status write failed", "path", p.statusPath, "error", err)
		}
	}
}
