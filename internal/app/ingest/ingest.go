package ingest

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"github.com/Galdoba/lazyam3/internal/domain/ingest"
	"github.com/Galdoba/lazyam3/internal/infra/fso"
	"github.com/Galdoba/lazyam3/internal/infra/logging"
)

// Ingest implements ingest.Organizer by scanning a directory, probing each
// regular file with ffprobe, measuring the unit's media file, and returning a
// MediaUnit.
type Ingest struct {
	ffprobeBinary string
	analyzer      ingest.Analyzer
	logger        *logging.Logger
}

// New creates an Ingest that uses the given ffprobe binary path and analyzer.
func New(ffprobeBinaryPath string, analyzer ingest.Analyzer, logger *logging.Logger) *Ingest {
	return &Ingest{ffprobeBinary: ffprobeBinaryPath, analyzer: analyzer, logger: logger}
}

// Ingest scans dir for regular files, probes each with ffprobe, and returns
// a MediaUnit. Non-regular entries (directories, symlinks, etc.) are skipped.
// Subtitle sidecar files (.srt, .ass, .ssa) that ffprobe cannot probe are
// recorded in Filenames so the pipeline can later classify them as SRT or HSUB.
// The unit's media file is measured once, and a run that produced no
// measurement is recorded on the unit as its reason rather than returned.
func (ing *Ingest) Ingest(ctx context.Context, dir string) (ingest.MediaUnit, error) {
	if ing.logger != nil {
		ing.logger.Debug("ingesting directory", "dir", dir)
	}
	fls, err := os.ReadDir(dir)
	if err != nil {
		return ingest.MediaUnit{}, err
	}
	dirData := make(map[string][]byte)
	sidecars := make([]string, 0)
	prober := fso.NewProber(ing.ffprobeBinary, ing.logger)
	for _, f := range fls {
		if !f.Type().IsRegular() {
			continue
		}
		if f.Name() == "metadata.json" {
			continue
		}
		path := filepath.Join(dir, f.Name())
		data, err := prober.ProbeFile(path)
		if err != nil {
			if isSubtitle(f.Name()) {
				sidecars = append(sidecars, f.Name())
				continue
			}
			if ing.logger != nil {
				ing.logger.Warn("skipping non-media file", "file", path, "error", err)
			}
			continue
		}
		dirData[f.Name()] = data
	}
	mu, err := ingest.NewMediaUnit(dirData)
	if err != nil {
		return ingest.MediaUnit{}, err
	}
	mu.Filenames = append(mu.Filenames, sidecars...)
	mu.Interlace = ing.measure(ctx, dir, mu)
	return mu, nil
}

// measure runs one analysis pass over the unit's media file. A run that produced
// no measurement stays as data on the fact, so a unit that cannot be measured is
// still processed.
func (ing *Ingest) measure(ctx context.Context, dir string, mu ingest.MediaUnit) ingest.Interlace {
	name := mediaFile(mu)
	if name == "" {
		return ingest.Interlace{Reason: "no media file was measured"}
	}
	path := filepath.Join(dir, name)
	fact, err := ing.analyzer.Analyze(ctx, path)
	if err != nil {
		if ing.logger != nil {
			ing.logger.Warn("interlace analysis failed", "file", path, "error", err)
		}
		return ingest.Interlace{File: path, Reason: err.Error()}
	}
	return fact
}

// mediaFile names the file the unit is built from: the first ordered unit file,
// and only when the unit has a video stream that can be measured.
func mediaFile(mu ingest.MediaUnit) string {
	if len(mu.Filenames) == 0 {
		return ""
	}
	for _, s := range mu.Streams {
		if s.Kind == ingest.StreamKindVideo {
			return mu.Filenames[0]
		}
	}
	return ""
}

// isSubtitle returns true when the filename ends with a known subtitle extension.
func isSubtitle(name string) bool {
	l := strings.ToLower(name)
	return strings.HasSuffix(l, ".srt") || strings.HasSuffix(l, ".ass") || strings.HasSuffix(l, ".ssa")
}
