package commands

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/urfave/cli/v3"

	"github.com/Galdoba/lazyam3/internal/app"
	"github.com/Galdoba/lazyam3/internal/infra/config"
	"github.com/Galdoba/lazyam3/internal/infra/logging"
)

func testModules(t *testing.T, cfg config.Config) *app.AppModules {
	t.Helper()
	logPath := filepath.Join(t.TempDir(), "command.log")
	logger, err := logging.NewLogger(config.Logging{Path: logPath, Level: "warn"})
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}
	t.Cleanup(func() { logger.Close() })
	return &app.AppModules{Config: cfg, Logger: logger}
}

func TestProcessStartupResolvesTheAnalysisBinary(t *testing.T) {
	resolved, err := analysisBinary("ffmpeg")
	if err != nil {
		t.Fatalf("analysisBinary(ffmpeg): %v", err)
	}
	if !filepath.IsAbs(resolved) {
		t.Errorf("resolved binary must be an absolute path, got %q", resolved)
	}
}

func TestProcessStartupFailsWhenTheAnalysisBinaryIsMissing(t *testing.T) {
	cfg := config.Config{}
	cfg.ScriptGeneration.FfmpegBinary = "no-such-ffmpeg"
	modules := testModules(t, cfg)

	err := cmdProcessAction(modules)(context.Background(), &cli.Command{})
	if err == nil {
		t.Fatal("startup must fail when the analysis binary is missing")
	}
	if !strings.Contains(err.Error(), "no-such-ffmpeg") {
		t.Errorf("startup error must name the binary, got: %v", err)
	}
}
