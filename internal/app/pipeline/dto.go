package pipeline

import (
	"time"

	"github.com/Galdoba/lazyam3/internal/domain/ingest"
	"github.com/Galdoba/lazyam3/internal/domain/metadata"
	"github.com/Galdoba/lazyam3/internal/domain/script"
	"github.com/Galdoba/lazyam3/internal/infra/config"
	"github.com/Galdoba/lazyam3/internal/infra/persistence/jsonstore"
	"github.com/Galdoba/lazyam3/internal/platform"
)

// Logger is the structured logging port used by the pipeline.
// Both *slog.Logger and infra logging.Logger satisfy it.
type Logger interface {
	Debug(msg string, args ...any)
	Info(msg string, args ...any)
	Warn(msg string, args ...any)
	Error(msg string, args ...any)
}

// StatusWriter is the status bar port used by the pipeline.
type StatusWriter interface {
	Write(status string)
}

// Options configures the Pipeline at construction time.
type Options struct {
	// Infra
	Logger     Logger
	Status     StatusWriter
	Events     chan PipelineEvent
	Store      *jsonstore.Store // processing history store (optional; nil when disabled)
	ErrorStore *jsonstore.Store // error log store; only renders with an error sidecar are recorded

	// Domain ports
	Ingest   ingest.Organizer
	Metadata metadata.ProductRepository
	Renderer script.Renderer

	// PathBuilder for platform-agnostic path construction.
	PathBuilder platform.PathBuilder

	// Config
	SourceDir               string
	Destination             string
	DryRun                  bool
	HardsubTag              string              // filename tag marking sidecar subtitles as hardsub (burn-in)
	Harsub                  script.HarsubConfig // hardsub burn-in parameters for the subtitles filter
	FfmpegBinary            string              // path to ffmpeg binary for generated scripts
	InterlaceScoreThreshold float64             // measured share that fires the deinterlace filter
	ExecutorPaths           map[string]string   // executor filesystem paths from config
	PollInterval            time.Duration       // interval between scan passes; 0 → default
	DormancyPeriod          time.Duration       // sleep after each pass; 0 → disabled (polling)
	CFG                     config.Config
}

// PipelineEvent is a signal emitted by the Pipeline during processing.
type PipelineEvent struct {
	Type  EventType
	ID    int64
	Error error
}

// RunOutput summarizes pipeline processing results.
type RunOutput struct {
	Processed int // units that completed the configured chain
	Failed    int // units that failed ingest/metadata/script
}

// EventType identifies the kind of event.
type EventType string

const (
	EventUnitDone   EventType = "unit_done"
	EventUnitFailed EventType = "unit_failed"
	EventScanDone   EventType = "scan_done"
)
