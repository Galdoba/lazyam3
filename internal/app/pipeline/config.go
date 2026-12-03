package pipeline

import (
	"fmt"
	"os"
	path "path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/Galdoba/lazyam3/internal/domain/callname"
	"github.com/Galdoba/lazyam3/internal/domain/ingest"
	"github.com/Galdoba/lazyam3/internal/domain/metadata"
	"github.com/Galdoba/lazyam3/internal/domain/script"
	"github.com/Galdoba/lazyam3/internal/infra/config"
)

// defaultPriority is written into generated scripts until config (task 10)
// exposes Environment.Priority.
const defaultPriority = 6

// buildScriptConfig assembles the domain ScriptConfig for one unit.
// Environment paths are read from executorPaths (executor filesystem).
// Predictions are computed against the executor's target path so that
// ffmpeg output paths are accessible to the executor.
// The script destination is named by OUTBASE extracted from predictions.
func buildScriptConfig(unit ingest.MediaUnit, prod metadata.Product, root string, executorPaths map[string]string, hardsubTag, externalFfmpegBinary string, harsub script.HarsubConfig, interlaceThreshold float64) (script.ScriptConfig, error) {
	if root == "" {
		return script.ScriptConfig{}, fmt.Errorf("pipeline: destination root is required")
	}
	if executorPaths == nil {
		executorPaths = map[string]string{}
	}

	streams := make([]ingest.Stream, 0, len(unit.Streams))
	for _, s := range unit.Streams {
		streams = append(streams, s)
	}
	slices.SortFunc(streams, func(a, b ingest.Stream) int {
		if a.FileIndex != b.FileIndex {
			return a.FileIndex - b.FileIndex
		}
		return a.Index - b.Index
	})

	// Predict outputs use the executor's target path — where rendered
	// video/audio files will land after the script runs.
	renderRoot := toSlash(executorPaths["target"])
	if renderRoot == "" {
		renderRoot = joinPreserveUNC(toSlash(root), "target")
	}

	// Predict script destination uses the generator output directory.
	scriptRoot := toSlash(root)

	// Predict outputs from the full MediaUnit — this is the single source
	// of truth for output file names. Called before the script domain is
	// touched, so predictions drive all downstream logic.
	timestamp := newPRTTimestamp()
	unit.PRTTimestamp = timestamp
	predictions := callname.PredictOutputs(prod, unit, renderRoot, hardsubTag)

	// Build call names for all unit files (original filename → call name).
	callNames, err := callname.BuildInputNames(prod, unit.Filenames, timestamp)
	if err != nil {
		return script.ScriptConfig{}, fmt.Errorf("build call names for unit %d: %w", unit.ID, err)
	}

	// Derive SRT and HSUB from original filenames.
	srt, hsub := findSubtitle(unit.Filenames, hardsubTag)

	// Resolve SRT and HSUB file paths to their call names.
	srtCall := callNames[srt]
	hsubCall := callNames[hsub]

	// Generate script filename using compact naming format (e.g. Show_s01e06_PRT261023120000.sh).
	destination := callname.PredictScriptName(prod, unit, scriptRoot, hardsubTag, timestamp)

	// Derive script name (basename without .sh) for execution-signal markers.
	scriptName := filepath.Base(destination)
	scriptName = strings.TrimSuffix(scriptName, filepath.Ext(destination))

	// Normalize all executor paths for Windows
	buffer := toSlash(executorPaths["buffer"])
	if buffer == "" {
		buffer = toSlash(root)
	}
	inProgress := toSlash(executorPaths["in_progress"])
	if inProgress == "" {
		inProgress = toSlash(root)
	}
	done := toSlash(executorPaths["done"])
	if done == "" {
		done = toSlash(root)
	}
	notifications := toSlash(executorPaths["notifications"])
	if notifications == "" {
		notifications = toSlash(root)
	}
	archive := toSlash(executorPaths["archive"])
	if archive == "" {
		archive = joinPreserveUNC(toSlash(root), "archive")
	}

	// Metadata dir uses the executor's buffer path so marker lines reference
	// the executor's metadata location (e.g. /home/pemaltynov/IN/metadata).
	metadataDir := path.Join(buffer, "metadata")

	return script.ScriptConfig{
		Filenames:               unit.Filenames,
		Streams:                 streams,
		SRT:                     srtCall,
		HSUBFile:                hsubCall,
		Product:                 prod,
		Predictions:             predictions,
		CallNames:               callNames,
		PRTTimestamp:            timestamp,
		ExternalFfmpegBinary:    externalFfmpegBinary,
		Harsub:                  harsub,
		Interlace:               unit.Interlace,
		InterlaceScoreThreshold: interlaceThreshold,
		ScriptName:              scriptName,
		Env: script.Environment{
			Buffer:        buffer,
			InProgress:    inProgress,
			Done:          done,
			Notifications: notifications,
			Archive:       archive,
			TargetRoot:    renderRoot,
			Priority:      defaultPriority,
			MetadataDir:   metadataDir,
		},
		Destination: destination,
	}, nil
}

var prtMu sync.Mutex

var lastPRTSec int64

func newPRTTimestamp() string {
	prtMu.Lock()
	defer prtMu.Unlock()

	sec := time.Now().Unix()
	if sec <= lastPRTSec {
		sec = lastPRTSec + 1
	}
	lastPRTSec = sec

	return time.Unix(sec, 0).Format("060102150405")
}

// toSlash normalizes a path to use forward slashes (Windows → Unix).
func toSlash(path string) string {
	if path == "" {
		return ""
	}
	return filepath.ToSlash(path)
}

// joinPreserveUNC joins root and subpath using path.Join, preserving a leading
// "//" UNC prefix (e.g. "//server/share/root" → "//server/share/root/target").
func joinPreserveUNC(root, subpath string) string {
	isUnc := strings.HasPrefix(root, "//")
	joined := path.Join(root, subpath)
	if isUnc && strings.HasPrefix(joined, "/") && !strings.HasPrefix(joined, "//") {
		return "//" + joined[1:]
	}
	return joined
}

// EnsureEnvDirs creates the work-directory tree under the output root that
// generated scripts assume to exist: buffer, in_progress, done (plus done/bash
// for script self-archiving), notifications, target, and scripts.
// Layout is defined here next to buildScriptConfig — keep them in sync.
// NOTE: This function is kept for backward compatibility but is no longer
// called by the pipeline when executor paths are configured.
func EnsureEnvDirs(root string) error {
	if root == "" {
		return fmt.Errorf("pipeline: destination root is required")
	}
	for _, dir := range []string{
		"buffer",
		"in_progress",
		"done/bash",
		"notifications",
		"target",
		"scripts",
	} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			return fmt.Errorf("create env dir %q: %w", dir, err)
		}
	}
	return nil
}

// findSubtitle splits subtitle filenames into the external subtitle (SRT,
// copied to target) and the hardsub file (HSUBFile, burned in). A sidecar
// whose name contains hardsubTag (case-insensitive) is treated as a hardsub;
// empty tag disables detection (all subtitles become SRT). First match in
// unit file order wins for each role.
func findSubtitle(filenames []string, hardsubTag string) (srt, hsub string) {
	for _, f := range filenames {
		if !isSubtitle(f) {
			continue
		}
		if hardsubTag != "" && strings.Contains(strings.ToLower(f), strings.ToLower(hardsubTag)) {
			if hsub == "" {
				hsub = f
			}
			continue
		}
		if srt == "" {
			srt = f
		}
	}
	return srt, hsub
}

// isSubtitle returns true when name ends with a known subtitle extension.
func isSubtitle(name string) bool {
	l := strings.ToLower(name)
	return strings.HasSuffix(l, ".srt") || strings.HasSuffix(l, ".ass") || strings.HasSuffix(l, ".ssa")
}

// HardsubRulesToDomain converts infra config HardsubRules to domain HarsubConfig.
func HardsubRulesToDomain(r config.HardsubRules) script.HarsubConfig {
	return script.HarsubConfig{
		OriginalSize:    r.OriginalSize,
		FontName:        r.FontName,
		FontSize:        r.FontSize,
		PrimaryColour:   r.PrimaryColour,
		SecondaryColour: r.SecondaryColour,
		OutlineColour:   r.OutlineColour,
		BackColour:      r.BackColour,
		Underline:       r.Underline,
		StrikeOut:       r.StrikeOut,
		ScaleX:          r.ScaleX,
		ScaleY:          r.ScaleY,
		Spacing:         r.Spacing,
		Angle:           r.Angle,
		BorderStyle:     r.BorderStyle,
		Outline:         r.Outline,
		Shadow:          r.Shadow,
		Alignment:       r.Alignment,
		MarginL:         r.MarginL,
		MarginR:         r.MarginR,
		MarginV:         r.MarginV,
		Encoding:        r.Encoding,
	}
}
