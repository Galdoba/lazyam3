package commands

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"time"

	"github.com/urfave/cli/v3"

	"github.com/Galdoba/lazyam3/internal/app"
	"github.com/Galdoba/lazyam3/internal/app/ingest"
	"github.com/Galdoba/lazyam3/internal/app/pipeline"
	"github.com/Galdoba/lazyam3/internal/infra/config"
	"github.com/Galdoba/lazyam3/internal/infra/idet"
	"github.com/Galdoba/lazyam3/internal/infra/metadata"
	scriptinfra "github.com/Galdoba/lazyam3/internal/infra/script"
	"github.com/Galdoba/lazyam3/internal/platform"
)

const (
	pathIn       = "source-root"
	pathOut      = "target-root"
	pathFfprobe  = "ffprobe-path"
	pathFFmpeg   = "ffmpeg-path"
	pathMetadata = "metadata-path"
	pathOnce     = "once"
	pathDormancy = "dormancy"
)

// CMDProcess is the process command — scans input directory, resolves metadata,
// and generates rendering scripts.
func CMDProcess(modules *app.AppModules) *cli.Command {
	return &cli.Command{
		Name:        "process",
		Usage:       "scan input directory and generate rendering scripts",
		Description: "Scans the input directory for media files, resolves product metadata, and generates ffmpeg rendering scripts.",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    pathIn,
				Aliases: []string{"in"},
				Usage:   "input directory",
			},
			&cli.StringFlag{
				Name:    pathOut,
				Aliases: []string{"out"},
				Usage:   "output directory",
			},
			&cli.StringFlag{
				Name:  pathFfprobe,
				Usage: "path to ffprobe binary",
			},
			&cli.StringFlag{
				Name:  pathFFmpeg,
				Usage: "path to the ffmpeg binary lazyam3 runs itself",
			},
			&cli.StringFlag{
				Name:  pathMetadata,
				Usage: "path to metadata.json",
			},
			&cli.BoolFlag{
				Name:  pathOnce,
				Usage: "run a single scan pass and exit instead of polling",
			},
			&cli.DurationFlag{
				Name:  pathDormancy,
				Usage: "dormancy period between scan passes (0 = disabled, uses polling)",
			},
		},
		Action: cmdProcessAction(modules),
	}
}

func cmdProcessAction(modules *app.AppModules) cli.ActionFunc {
	return func(ctx context.Context, c *cli.Command) error {
		cfg := modules.Config
		logger := modules.Logger.Group("command")
		logger.Info("create pipeline")

		generatorBinaryName := generatorBinary(c, cfg)
		analysisBinaryPath, err := analysisBinary(generatorBinaryName)
		if err != nil {
			logger.Error("analysis binary not found", "binary", generatorBinaryName)
			return err
		}
		scriptBinaryName := scriptBinary(cfg)

		sourceDir := nonEmpty(c.String(pathIn), cfg.Paths.GeneratorInput())
		if sourceDir == "" {
			logger.Error("source directory required (flag or config field)")
			return fmt.Errorf("source directory required (--%s string or config field)", pathIn)
		}
		ffprobeBinary := nonEmpty(c.String(pathFfprobe), cfg.Paths.GeneratorFFprobe(), "ffprobe")

		metadataPath := nonEmpty(c.String(pathMetadata), cfg.Paths.GeneratorMetadata())
		if metadataPath == "" {
			logger.Error("metadata path required (flag or config field)")
			return fmt.Errorf("metadata path required (--%s string or config field)", pathMetadata)
		}
		mdRepo, err := metadata.New(modules.Logger, metadataPath)
		if err != nil {
			return fmt.Errorf("failed to load metadata from %q: %w", metadataPath, err)
		}

		store, err := modules.Store()
		if err != nil {
			return fmt.Errorf("failed to initialize store: %w", err)
		}

		errorStore, err := modules.ErrorStore()
		if err != nil {
			return fmt.Errorf("failed to initialize error store: %w", err)
		}

		if err := modules.EnsureStatusFile(); err != nil {
			return err
		}

		destination := nonEmpty(c.String(pathOut), cfg.Paths.GeneratorOutput())
		if destination == "" {
			logger.Error("output directory required (flag or config field)")
			return fmt.Errorf("output directory required (--%s string or config field)", pathOut)
		}

		events := make(chan pipeline.PipelineEvent, 100)

		dormancy := c.Duration(pathDormancy)
		if dormancy <= 0 {
			dormancy = time.Duration(cfg.Pipeline.DormancyPeriod) * time.Second
		}

		p := pipeline.NewPipeline(pipeline.Options{
			Logger: modules.Logger.Group("pipeline"),
			Status: platform.NewStatusWriter(),
			Ingest: ingest.New(ffprobeBinary, &idet.Detector{
				FFmpegPath: analysisBinaryPath,
				Timeout:    scanTimeout(cfg.ScriptGeneration.InterlaceScanTimeout),
			}, modules.Logger.Group("ingest")),
			Metadata: mdRepo,
			Renderer: scriptinfra.New(
				scriptinfra.WithLogger(modules.Logger.Group("renderer"))),
			Events:                  events,
			Store:                   store,
			ErrorStore:              errorStore,
			SourceDir:               sourceDir,
			Destination:             destination,
			DryRun:                  false,
			HardsubTag:              cfg.ScriptGeneration.Hardsub.Tag,
			Harsub:                  pipeline.HardsubRulesToDomain(cfg.ScriptGeneration.Hardsub),
			ExternalFfmpegBinary:    scriptBinaryName,
			InterlaceScoreThreshold: cfg.ScriptGeneration.InterlaceScoreThreshold,
			ExecutorPaths:           cfg.Paths.Executor,
			DormancyPeriod:          dormancy,
			PathBuilder:             platform.NewPathBuilder(destination),
			CFG:                     cfg,
		})

		// TODO: start event consumer goroutine (analytics, TUI, etc.)
		eventsDone := make(chan struct{})
		go func() {
			defer close(eventsDone)
			for e := range events {
				switch e.Type {
				case pipeline.EventUnitDone:
					logger.Debug("unit done", "id", e.ID)
				case pipeline.EventUnitFailed:
					logger.Warn("unit failed", "id", e.ID, "error", e.Error)
				}
			}
		}()

		var out pipeline.RunOutput
		if c.Bool(pathOnce) {
			out, err = p.RunOnce(ctx)
		} else {
			out, err = p.Run(ctx)
		}
		// drain pending events before the summary so log order matches reality
		close(events)
		<-eventsDone
		switch {
		case err == nil:
			logger.Info("pipeline finished", "processed", out.Processed, "failed", out.Failed)
		case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
			logger.Info("pipeline stopped", "processed", out.Processed, "failed", out.Failed)
		default:
			logger.Error("pipeline failed", "error", err, "processed", out.Processed, "failed", out.Failed)
			return err
		}
		return nil
	}
}

// generatorBinary resolves the program lazyam3 runs itself: flag, config field,
// then default.
func generatorBinary(c *cli.Command, cfg config.Config) string {
	return nonEmpty(c.String(pathFFmpeg), cfg.Paths.GeneratorFFmpeg(), "ffmpeg")
}

// scriptBinary is the command name a generated script carries. It is taken
// verbatim from its own setting, because it is valid on the machine that
// executes the script rather than on the machine that generates it.
func scriptBinary(cfg config.Config) string {
	return cfg.ScriptGeneration.ExternalFfmpegBinary
}

// analysisBinary resolves the binary the idet pass runs, so a systemic
// misconfiguration is reported once at startup instead of once per file.
func analysisBinary(binary string) (string, error) {
	resolved, err := exec.LookPath(binary)
	if err != nil {
		return "", fmt.Errorf("could not find analysis binary %q: %w", binary, err)
	}
	return resolved, nil
}

func scanTimeout(seconds int) time.Duration {
	if seconds <= 0 {
		return idet.DefaultTimeout
	}
	return time.Duration(seconds) * time.Second
}

func nonEmpty(str ...string) string {
	for _, s := range str {
		if s != "" {
			return s
		}
	}
	return ""
}
