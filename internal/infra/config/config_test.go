package config

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	cfg := defaultCFG()

	if cfg.Paths.GeneratorInput() != "/path/to/lazyam3/input" {
		t.Errorf("Paths.Generator.InputDirectory = %q, want %q", cfg.Paths.GeneratorInput(), "/path/to/lazyam3/input")
	}
	if cfg.Paths.GeneratorOutput() != "/path/to/lazyam3/output" {
		t.Errorf("Paths.Generator.OutputDirectory = %q, want %q", cfg.Paths.GeneratorOutput(), "/path/to/lazyam3/output")
	}
	if cfg.Paths.GeneratorMetadata() != "/path/to/lazyam3/metadata.json" {
		t.Errorf("Paths.Generator.MetadataPath = %q, want %q", cfg.Paths.GeneratorMetadata(), "/path/to/lazyam3/metadata.json")
	}
	if cfg.Logger.Level != "info" {
		t.Errorf("Logger.Level = %q, want %q", cfg.Logger.Level, "info")
	}
	if cfg.Logger.Terminal != true {
		t.Errorf("Logger.Terminal = %v, want %v", cfg.Logger.Terminal, true)
	}
	if cfg.Storage.Path != "/path/to/lazyam3/storage.json" {
		t.Errorf("Storage.Path = %q, want %q", cfg.Storage.Path, "/path/to/lazyam3/storage.json")
	}
	if cfg.ScriptGeneration.Hardsub.Tag != "Forsirovannye" {
		t.Errorf("ScriptGeneration.Hardsub.Tag = %q, want %q", cfg.ScriptGeneration.Hardsub.Tag, "Forsirovannye")
	}
}

func TestDefaultConfig_ContainsPlaceholders(t *testing.T) {
	cfg := defaultCFG()

	if cfg.Paths.GeneratorInput() != "/path/to/lazyam3/input" {
		t.Errorf("Paths.Generator.InputDirectory = %q, want self-documenting placeholder %q", cfg.Paths.GeneratorInput(), "/path/to/lazyam3/input")
	}
	if cfg.Paths.GeneratorOutput() != "/path/to/lazyam3/output" {
		t.Errorf("Paths.Generator.OutputDirectory = %q, want self-documenting placeholder %q", cfg.Paths.GeneratorOutput(), "/path/to/lazyam3/output")
	}
	if cfg.Paths.GeneratorMetadata() != "/path/to/lazyam3/metadata.json" {
		t.Errorf("Paths.Generator.MetadataPath = %q, want self-documenting placeholder %q", cfg.Paths.GeneratorMetadata(), "/path/to/lazyam3/metadata.json")
	}
	if cfg.Storage.Path != "/path/to/lazyam3/storage.json" {
		t.Errorf("Storage.Path = %q, want self-documenting placeholder %q", cfg.Storage.Path, "/path/to/lazyam3/storage.json")
	}
	if cfg.Logger.Path != "/path/to/lazyam3/lazyam3.log" {
		t.Errorf("Logger.Path = %q, want self-documenting placeholder %q", cfg.Logger.Path, "/path/to/lazyam3/lazyam3.log")
	}
}

func TestDefaultConfig_FfprobeBinary(t *testing.T) {
	cfg := defaultCFG()
	if cfg.Paths.GeneratorFFprobe() != "ffprobe" {
		t.Errorf("Paths.Generator.FfprobeBinary = %q, want %q", cfg.Paths.GeneratorFFprobe(), "ffprobe")
	}
}

func TestDefaultConfig_GeneratorFFmpegBinary(t *testing.T) {
	cfg := defaultCFG()
	if cfg.Paths.GeneratorFFmpeg() != "ffmpeg" {
		t.Errorf("Paths.GeneratorFFmpeg() = %q, want %q", cfg.Paths.GeneratorFFmpeg(), "ffmpeg")
	}
}

func TestLoad_GeneratorAndScriptBinariesDecodeSeparately(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("LAZYAM3_CONFIG", "")
	t.Setenv("LAZYAM3_CONFIG_PATH", "")
	toml := `[paths.generator]
input_directory = '/in'
output_directory = '/out'
metadata_path = '/meta.json'
ffmpeg_binary = '/opt/bin/ffmpeg'

[script_generation]
external_ffmpeg_binary = '/opt/bin/render-ffmpeg'
`
	path := writeConfig(t, toml)
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if cfg.Paths.GeneratorFFmpeg() != "/opt/bin/ffmpeg" {
		t.Errorf("Paths.GeneratorFFmpeg() = %q, want %q", cfg.Paths.GeneratorFFmpeg(), "/opt/bin/ffmpeg")
	}
	if cfg.ScriptGeneration.ExternalFfmpegBinary != "/opt/bin/render-ffmpeg" {
		t.Errorf("ScriptGeneration.ExternalFfmpegBinary = %q, want %q", cfg.ScriptGeneration.ExternalFfmpegBinary, "/opt/bin/render-ffmpeg")
	}
	if cfg.Paths.GeneratorFFmpeg() == cfg.ScriptGeneration.ExternalFfmpegBinary {
		t.Error("generator and script settings decoded to the same value")
	}
}

func TestDefaultConfig_LoggerPath(t *testing.T) {
	cfg := defaultCFG()
	if cfg.Logger.Path != "/path/to/lazyam3/lazyam3.log" {
		t.Errorf("Logger.Path = %q, want %q", cfg.Logger.Path, "/path/to/lazyam3/lazyam3.log")
	}
}

func TestIsDefault(t *testing.T) {
	if !defaultCFG().IsDefault() {
		t.Error("IsDefault() for the built-in default: want true, got false")
	}

	cfg := defaultCFG()
	cfg.Paths.Generator.InputDirectory = "/home/user/lazyam3/input"
	if cfg.IsDefault() {
		t.Error("IsDefault() for a user-edited config: want false, got true")
	}
}

func TestLoad_DefaultConfigDetected(t *testing.T) {
	homeDir := t.TempDir()
	t.Setenv("HOME", homeDir)
	t.Setenv("LAZYAM3_CONFIG", "")
	t.Setenv("LAZYAM3_CONFIG_PATH", "")

	cfg, err := Load("")
	if !errors.Is(err, ErrDefaultConfig) {
		t.Fatalf("Load() on fresh install: want ErrDefaultConfig, got %v", err)
	}
	var defErr *DefaultConfigError
	if !errors.As(err, &defErr) {
		t.Fatalf("Load() on fresh install: want *DefaultConfigError, got %T", err)
	}
	wantPath := filepath.Join(homeDir, ".config", "lazyam3", "config.toml")
	if defErr.ConfigPath != wantPath {
		t.Errorf("DefaultConfigError.ConfigPath = %q, want %q", defErr.ConfigPath, wantPath)
	}
	if !reflect.DeepEqual(cfg, Config{}) {
		t.Errorf("Load() on fresh install: want zero Config on error, got %+v", cfg)
	}
}

func TestLoad_UserConfigNotDefault(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("LAZYAM3_CONFIG", "")
	t.Setenv("LAZYAM3_CONFIG_PATH", "")
	toml := `[paths.generator]
input_directory = '/home/user/lazyam3/input'
output_directory = '/home/user/lazyam3/output'
metadata_path = '/home/user/lazyam3/metadata.json'

[storage]
path = '/home/user/lazyam3/storage.json'
`
	path := writeConfig(t, toml)
	if _, err := Load(path); err != nil {
		t.Fatalf("Load() with user-edited config: want nil error, got %v", err)
	}
}

func TestLoad_ExplicitConfigEqualToDefault(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("LAZYAM3_CONFIG", "")
	t.Setenv("LAZYAM3_CONFIG_PATH", "")
	toml := `[paths.generator]
input_directory = '/path/to/lazyam3/input'
output_directory = '/path/to/lazyam3/output'
metadata_path = '/path/to/lazyam3/metadata.json'

[storage]
path = '/path/to/lazyam3/storage.json'
`
	path := writeConfig(t, toml)
	if _, err := Load(path); !errors.Is(err, ErrDefaultConfig) {
		t.Fatalf("Load() with an explicit config equal to the default: want ErrDefaultConfig, got %v", err)
	}
}

func TestDefaultConfig_PassesValidation(t *testing.T) {
	if err := defaultCFG().Validate(); err != nil {
		t.Errorf("defaultCFG().Validate() = %v, want nil", err)
	}
}

func TestConfig_ValidateBadLevel(t *testing.T) {
	tests := []string{"bogus", "WARNING", "infoo", ""}
	for _, lvl := range tests {
		cfg := defaultCFG()
		cfg.Logger.Level = lvl
		if err := cfg.Validate(); err == nil {
			t.Errorf("Validate() with level %q: want error, got nil", lvl)
		}
	}
}

func TestConfig_ValidateEmptyGeneratorPath(t *testing.T) {
	cfg := defaultCFG()
	for _, field := range []string{"input_directory", "output_directory", "metadata_path"} {
		switch field {
		case "input_directory":
			cfg.Paths.Generator.InputDirectory = ""
		case "output_directory":
			cfg.Paths.Generator.OutputDirectory = ""
		case "metadata_path":
			cfg.Paths.Generator.MetadataPath = ""
		}
		if err := cfg.Validate(); err == nil {
			t.Errorf("Validate() with empty %s: want error, got nil", field)
		}
	}
}

func TestConfig_ValidateMissingExecutorPath(t *testing.T) {
	cfg := defaultCFG()
	for _, key := range requiredExecutorPaths {
		cfg.Paths.Executor[key] = ""
		if err := cfg.Validate(); err == nil {
			t.Errorf("Validate() with empty executor path %q: want error, got nil", key)
		}
		cfg.Paths.Executor[key] = defaultCFG().Paths.Executor[key]
	}
}

func TestConfig_ValidateEmptyWritablePaths(t *testing.T) {
	base := defaultCFG()
	tests := []struct {
		name string
		mut  func(cfg *Config)
	}{
		{"logger.path", func(cfg *Config) { cfg.Logger.Path = "" }},
		{"storage.path", func(cfg *Config) { cfg.Storage.Path = "" }},
		{"storage.error_store_path", func(cfg *Config) { cfg.Storage.ErrorStorePath = "" }},
		{"storage.status_path", func(cfg *Config) { cfg.Storage.StatusPath = "" }},
	}
	for _, tc := range tests {
		cfg := base
		tc.mut(&cfg)
		if err := cfg.Validate(); err == nil {
			t.Errorf("Validate() with empty %s: want error, got nil", tc.name)
		}
	}
}

func TestDefaultConfig_StatusPath(t *testing.T) {
	cfg := defaultCFG()
	if cfg.Storage.StatusPath != "/path/to/lazyam3/status.json" {
		t.Errorf("Storage.StatusPath = %q, want %q", cfg.Storage.StatusPath, "/path/to/lazyam3/status.json")
	}
}

func TestDefaultConfig_ExecutorMapSeeded(t *testing.T) {
	cfg := defaultCFG()
	if cfg.Paths.Executor == nil {
		t.Fatal("Paths.Executor should not be nil")
	}
	tests := map[string]string{
		"target":        "/path/to/lazyam3/output/target",
		"buffer":        "/path/to/lazyam3/output",
		"in_progress":   "/path/to/lazyam3/output",
		"done":          "/path/to/lazyam3/output",
		"notifications": "/path/to/lazyam3/output",
		"archive":       "/path/to/lazyam3/output/archive",
	}
	if len(cfg.Paths.Executor) != len(tests) {
		t.Errorf("Paths.Executor has %d entries, want %d", len(cfg.Paths.Executor), len(tests))
	}
	for key, want := range tests {
		if got := cfg.Paths.ExecutorPath(key); got != want {
			t.Errorf("Paths.ExecutorPath(%q) = %q, want %q", key, got, want)
		}
	}
}

func TestLoad_ValidateRejectsBadLevel(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("LAZYAM3_CONFIG", "")
	t.Setenv("LAZYAM3_CONFIG_PATH", "")
	toml := `[paths.generator]
input_directory = '/in'
output_directory = '/out'
metadata_path = '/meta.json'

[logger]
level = 'bogus'
`
	path := writeConfig(t, toml)
	if _, err := Load(path); err == nil {
		t.Fatal("Load() with invalid logger.level: want error, got nil")
	}
}

func TestLoad_ValidateRejectsEmptyGeneratorPath(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("LAZYAM3_CONFIG", "")
	t.Setenv("LAZYAM3_CONFIG_PATH", "")
	toml := `[paths.generator]
input_directory = ''
output_directory = '/out'
metadata_path = '/meta.json'
`
	path := writeConfig(t, toml)
	if _, err := Load(path); err == nil {
		t.Fatal("Load() with empty input_directory: want error, got nil")
	}
}

func writeConfig(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.toml")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestTOML_ParseExecutorPaths(t *testing.T) {
	toml := `[paths]
[paths.generator]
input_directory = '\\192.168.31.4\buffer\IN\examplesCopy\'
output_directory = '\\192.168.31.4\buffer\IN\'
metadata_path = '\\192.168.31.4\buffer\IN\@AMEDIA_IN\metadata.json'

[paths.executor]
archive = "/home/pemaltynov/IN/_DONE/bash/"
buffer = "/home/pemaltynov/IN/"
done = "/home/pemaltynov/IN/_DONE/"
in_progress = "/home/pemaltynov/IN/_IN_PROGRESS/"
target = "/mnt/pemaltynov/ROOT/EDIT/_amedia/"

[logger]
level = 'debug'
path = 'c:\Users\pemaltynov\.config\lazyam3\lazyam3.log'
terminal = true

[storage]
path = 'c:\Users\pemaltynov\.config\lazyam3\storage.json'

[script_generation]
[script_generation.hardsub]
tag = 'Forsirovannye'
`
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "test.toml")
	if err := os.WriteFile(path, []byte(toml), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}

	if cfg.Paths.Executor == nil {
		t.Fatal("Paths.Executor is nil")
	}

	tests := []struct {
		key      string
		expected string
	}{
		{"buffer", "/home/pemaltynov/IN/"},
		{"in_progress", "/home/pemaltynov/IN/_IN_PROGRESS/"},
		{"done", "/home/pemaltynov/IN/_DONE/"},
		{"target", "/mnt/pemaltynov/ROOT/EDIT/_amedia/"},
		{"archive", "/home/pemaltynov/IN/_DONE/bash/"},
	}

	for _, tc := range tests {
		got := cfg.Paths.ExecutorPath(tc.key)
		if got != tc.expected {
			t.Errorf("Paths.ExecutorPath(%q) = %q, want %q", tc.key, got, tc.expected)
		}
	}
}

func TestScriptGeneration_HardsubTag(t *testing.T) {
	cfg := defaultCFG()
	if cfg.ScriptGeneration.Hardsub.Tag != "Forsirovannye" {
		t.Errorf("ScriptGeneration.Hardsub.Tag = %q, want %q", cfg.ScriptGeneration.Hardsub.Tag, "Forsirovannye")
	}
}

func TestDefaultConfig_ErrorStorePath(t *testing.T) {
	cfg := defaultCFG()
	if cfg.Storage.ErrorStorePath != "/path/to/lazyam3/errors.json" {
		t.Errorf("Storage.ErrorStorePath = %q, want %q", cfg.Storage.ErrorStorePath, "/path/to/lazyam3/errors.json")
	}
}

func TestLoad_ErrorStorePathConfigured(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("LAZYAM3_CONFIG", "")
	t.Setenv("LAZYAM3_CONFIG_PATH", "")
	toml := `[paths.generator]
input_directory = '/home/user/lazyam3/input'
output_directory = '/home/user/lazyam3/output'
metadata_path = '/home/user/lazyam3/metadata.json'

[storage]
path = '/home/user/lazyam3/storage.json'
error_store_path = '/home/user/lazyam3/errors.json'
`
	path := writeConfig(t, toml)
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() with error_store_path: want nil error, got %v", err)
	}
	if cfg.Storage.ErrorStorePath != "/home/user/lazyam3/errors.json" {
		t.Errorf("Storage.ErrorStorePath = %q, want %q", cfg.Storage.ErrorStorePath, "/home/user/lazyam3/errors.json")
	}
}

func TestLoad_ErrorStorePathUnset(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("LAZYAM3_CONFIG", "")
	t.Setenv("LAZYAM3_CONFIG_PATH", "")
	toml := `[paths.generator]
input_directory = '/home/user/lazyam3/input'
output_directory = '/home/user/lazyam3/output'
metadata_path = '/home/user/lazyam3/metadata.json'

[storage]
path = '/home/user/lazyam3/storage.json'
`
	path := writeConfig(t, toml)
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() without error_store_path: want nil error, got %v", err)
	}
	if cfg.Storage.ErrorStorePath != "/path/to/lazyam3/errors.json" {
		t.Errorf("Storage.ErrorStorePath = %q, want default placeholder %q", cfg.Storage.ErrorStorePath, "/path/to/lazyam3/errors.json")
	}
}

func TestScriptGeneration_ExternalFfmpegBinary(t *testing.T) {
	cfg := defaultCFG()
	if cfg.ScriptGeneration.ExternalFfmpegBinary != "ffmpeg" {
		t.Errorf("ScriptGeneration.ExternalFfmpegBinary = %q, want %q", cfg.ScriptGeneration.ExternalFfmpegBinary, "ffmpeg")
	}
}

func TestScriptGeneration_InterlaceDefaults(t *testing.T) {
	cfg := defaultCFG()
	if cfg.ScriptGeneration.InterlaceScoreThreshold != 50.0 {
		t.Errorf("ScriptGeneration.InterlaceScoreThreshold = %v, want 50", cfg.ScriptGeneration.InterlaceScoreThreshold)
	}
	if cfg.ScriptGeneration.InterlaceScanTimeout != 300 {
		t.Errorf("ScriptGeneration.InterlaceScanTimeout = %v, want 300", cfg.ScriptGeneration.InterlaceScanTimeout)
	}
}

func TestScriptGeneration_InterlaceSettingsFromTOML(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("LAZYAM3_CONFIG", "")
	t.Setenv("LAZYAM3_CONFIG_PATH", "")
	toml := `[paths.generator]
input_directory = '/in'
output_directory = '/out'
metadata_path = '/meta.json'

[script_generation]
external_ffmpeg_binary = '/opt/bin/ffmpeg'
interlace_score_threshold = 35.5
interlace_scan_timeout = 120
`
	path := writeConfig(t, toml)
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if cfg.ScriptGeneration.InterlaceScoreThreshold != 35.5 {
		t.Errorf("ScriptGeneration.InterlaceScoreThreshold = %v, want 35.5", cfg.ScriptGeneration.InterlaceScoreThreshold)
	}
	if cfg.ScriptGeneration.InterlaceScanTimeout != 120 {
		t.Errorf("ScriptGeneration.InterlaceScanTimeout = %v, want 120", cfg.ScriptGeneration.InterlaceScanTimeout)
	}
}

func TestScriptGeneration_TOMLNewFormat(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("LAZYAM3_CONFIG", "")
	t.Setenv("LAZYAM3_CONFIG_PATH", "")
	toml := `[paths.generator]
input_directory = '/in'
output_directory = '/out'
metadata_path = '/meta.json'

[script_generation]
external_ffmpeg_binary = '/opt/bin/ffmpeg'

[script_generation.hardsub]
tag = 'NewFormatTag'
`
	path := writeConfig(t, toml)
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if cfg.ScriptGeneration.Hardsub.Tag != "NewFormatTag" {
		t.Errorf("ScriptGeneration.Hardsub.Tag = %q, want %q", cfg.ScriptGeneration.Hardsub.Tag, "NewFormatTag")
	}
	if cfg.ScriptGeneration.ExternalFfmpegBinary != "/opt/bin/ffmpeg" {
		t.Errorf("ScriptGeneration.ExternalFfmpegBinary = %q, want %q", cfg.ScriptGeneration.ExternalFfmpegBinary, "/opt/bin/ffmpeg")
	}
}

func TestScriptGeneration_DefaultConfig(t *testing.T) {
	cfg := defaultCFG()
	if cfg.ScriptGeneration.Hardsub.Tag == "" {
		t.Error("ScriptGeneration.Hardsub.Tag should be non-empty")
	}
	if cfg.ScriptGeneration.ExternalFfmpegBinary == "" {
		t.Error("ScriptGeneration.ExternalFfmpegBinary should be non-empty")
	}
}

func TestDefaultConfig_LoggerFormatText(t *testing.T) {
	cfg := defaultCFG()
	if cfg.Logger.FormatText != "{time} [{level}] {module}: {message} {attrs}" {
		t.Errorf("Logger.FormatText = %q, want the default template", cfg.Logger.FormatText)
	}
	if cfg.Logger.TimestampFormat != "06-01-02 15:04:05.000" {
		t.Errorf("Logger.TimestampFormat = %q, want %q", cfg.Logger.TimestampFormat, "06-01-02 15:04:05.000")
	}
}

func TestLoad_FormatTextInheritedWhenMissing(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("LAZYAM3_CONFIG", "")
	t.Setenv("LAZYAM3_CONFIG_PATH", "")
	toml := `[paths.generator]
input_directory = '/in'
output_directory = '/out'
metadata_path = '/meta.json'
`
	path := writeConfig(t, toml)
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if cfg.Logger.FormatText != defaultCFG().Logger.FormatText {
		t.Errorf("missing format_text must inherit the default: got %q", cfg.Logger.FormatText)
	}
	if cfg.Logger.TimestampFormat != defaultCFG().Logger.TimestampFormat {
		t.Errorf("missing timestamp_format must inherit the default: got %q", cfg.Logger.TimestampFormat)
	}
}
