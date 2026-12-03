package commands

import (
	"context"
	"os"
	"os/exec"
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
	cfg.Paths.Generator.FfmpegBinary = "no-such-ffmpeg"
	modules := testModules(t, cfg)

	err := cmdProcessAction(modules)(context.Background(), &cli.Command{})
	if err == nil {
		t.Fatal("startup must fail when the analysis binary is missing")
	}
	if !strings.Contains(err.Error(), "no-such-ffmpeg") {
		t.Errorf("startup error must name the binary, got: %v", err)
	}
}

func TestProcessGeneratorBinaryFlagTakesPrecedenceOverConfig(t *testing.T) {
	cfg := config.Config{}
	cfg.Paths.Generator.FfmpegBinary = "/config/measure-ffmpeg"
	c := CMDProcess(testModules(t, cfg))
	if err := c.Set(pathFFmpeg, "/flag/measure-ffmpeg"); err != nil {
		t.Fatalf("process command must expose the --%s flag: %v", pathFFmpeg, err)
	}
	if got := generatorBinary(c, cfg); got != "/flag/measure-ffmpeg" {
		t.Errorf("generatorBinary with the flag set = %q, want the flag value %q", got, "/flag/measure-ffmpeg")
	}
	if got := generatorBinary(&cli.Command{}, cfg); got != "/config/measure-ffmpeg" {
		t.Errorf("generatorBinary without the flag = %q, want the config field %q", got, "/config/measure-ffmpeg")
	}
	if got := generatorBinary(&cli.Command{}, config.Config{}); got != "ffmpeg" {
		t.Errorf("generatorBinary with nothing configured = %q, want the default %q", got, "ffmpeg")
	}
}

func TestProcessScriptBinaryIsTakenFromConfigUnchanged(t *testing.T) {
	cfg := config.Config{}
	cfg.Paths.Generator.FfmpegBinary = "/config/measure-ffmpeg"
	cfg.ScriptGeneration.ExternalFfmpegBinary = "render-ffmpeg-elsewhere"

	if got := scriptBinary(cfg); got != "render-ffmpeg-elsewhere" {
		t.Errorf("scriptBinary = %q, want the configured value unchanged", got)
	}
	if got := generatorBinary(&cli.Command{}, cfg); got != "/config/measure-ffmpeg" {
		t.Errorf("the script setting must not feed the generator side, got %q", got)
	}
}

func TestProcessStartupSucceedsWhenTheScriptNameIsAbsentHere(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skipf("ffmpeg is not present on this machine: %v", err)
	}

	dir := t.TempDir()
	sourceDir := filepath.Join(dir, "input")
	destination := filepath.Join(dir, "output")
	if err := os.MkdirAll(sourceDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(destination, 0o755); err != nil {
		t.Fatal(err)
	}
	metadataPath := filepath.Join(dir, "metadata.json")
	if err := os.WriteFile(metadataPath, []byte(`{"movies":[{"id":1,"title":"Test"}]}`), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg := config.Config{}
	cfg.Storage.Path = filepath.Join(dir, "storage.json")
	cfg.Storage.ErrorStorePath = filepath.Join(dir, "errors.json")
	cfg.Storage.StatusPath = filepath.Join(dir, "status.json")
	cfg.Paths.Generator.InputDirectory = sourceDir
	cfg.Paths.Generator.OutputDirectory = destination
	cfg.Paths.Generator.MetadataPath = metadataPath
	cfg.Paths.Generator.FfmpegBinary = "ffmpeg"
	scriptName := "no-such-ffmpeg-on-the-executing-machine"
	cfg.ScriptGeneration.ExternalFfmpegBinary = scriptName
	if _, err := exec.LookPath(scriptName); err == nil {
		t.Fatalf("the script name must be absent on the generating machine for this test: %q", scriptName)
	}

	modules := testModules(t, cfg)
	c := CMDProcess(modules)
	if err := c.Set(pathOnce, "true"); err != nil {
		t.Fatalf("Set(%q): %v", pathOnce, err)
	}

	if err := cmdProcessAction(modules)(context.Background(), c); err != nil {
		t.Fatalf("startup must succeed without searching the script name %q, got: %v", scriptName, err)
	}
}
