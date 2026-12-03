package config

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/Galdoba/appcontext/configmanager"
)

const (
	APPNAME = "lazyam3"
)

// ErrDefaultConfig is returned when the effective configuration equals the built-in default.
var ErrDefaultConfig = errors.New("default configuration in use")

// requiredConfigFields lists the config fields the user must fill in before processing can run.
var requiredConfigFields = []string{
	"paths.generator.input_directory",
	"paths.generator.output_directory",
	"paths.generator.metadata_path",
	"logger.path",
	"storage.path",
	"storage.error_store_path",
	"storage.status_path",
}

// requiredExecutorPaths lists the executor path keys that must be present and non-empty.
var requiredExecutorPaths = []string{"buffer", "in_progress", "done", "notifications", "archive", "target"}

// DefaultConfigError reports that the effective configuration equals the built-in default and
// the user must edit the pointed config file to fill in the required fields.
type DefaultConfigError struct {
	ConfigPath string
}

func (e *DefaultConfigError) Error() string {
	return fmt.Sprintf("default configuration in use: edit the config file %q and fill in the required fields (%s) to enable processing", e.ConfigPath, strings.Join(requiredConfigFields, ", "))
}

func (e *DefaultConfigError) Unwrap() error { return ErrDefaultConfig }

type Config struct {
	Paths            Paths            `toml:"paths"`
	Logger           Logging          `toml:"logger"`
	Storage          Storage          `toml:"storage"`
	ScriptGeneration ScriptGeneration `toml:"script_generation"`
	Pipeline         PipelineConfig   `toml:"pipeline"`
}

// ScriptGeneration holds all script-generation settings.
type ScriptGeneration struct {
	Hardsub                 HardsubRules `toml:"hardsub"`
	ExternalFfmpegBinary    string       `toml:"external_ffmpeg_binary,omitempty"`
	InterlaceScoreThreshold float64      `toml:"interlace_score_threshold"` // percent of decided frames that fires the deinterlace filter
	InterlaceScanTimeout    int          `toml:"interlace_scan_timeout"`    // seconds one analysis pass may run
}

// Harsub holds hardsub classification rules and burn-in parameters.
type HardsubRules struct {
	Tag string `toml:"tag"` // filename tag marking a sidecar subtitle as hardsub (burn-in)

	// Burn-in parameters for the ffmpeg subtitles filter.
	OriginalSize    string  `toml:"original_size"`
	FontName        string  `toml:"font_name"`
	FontSize        float64 `toml:"font_size"`
	PrimaryColour   string  `toml:"primary_colour"`
	SecondaryColour string  `toml:"secondary_colour"`
	OutlineColour   string  `toml:"outline_colour"`
	BackColour      string  `toml:"back_colour"`
	Underline       int     `toml:"underline"`
	StrikeOut       int     `toml:"strike_out"`
	ScaleX          float64 `toml:"scale_x"`
	ScaleY          float64 `toml:"scale_y"`
	Spacing         int     `toml:"spacing"`
	Angle           int     `toml:"angle"`
	BorderStyle     int     `toml:"border_style"`
	Outline         float64 `toml:"outline"`
	Shadow          int     `toml:"shadow"`
	Alignment       int     `toml:"alignment"`
	MarginL         int     `toml:"margin_l"`
	MarginR         int     `toml:"margin_r"`
	MarginV         int     `toml:"margin_v"`
	Encoding        int     `toml:"encoding"`
}

// Storage holds store settings. Currently only the path to the JSON file;
// when replacing jsonstore with a real database, DSN, timeouts, etc. will be added here.
type Storage struct {
	Path           string `toml:"path"`
	ErrorStorePath string `toml:"error_store_path"`
	StatusPath     string `toml:"status_path"`
}

// PipelineConfig holds pipeline-level settings.
type PipelineConfig struct {
	DormancyPeriod int `toml:"dormancy_period"` // seconds; 0 = disabled (current polling behaviour)
}

// GeneratorPaths holds directory paths used by the generator process.
type GeneratorPaths struct {
	InputDirectory  string `toml:"input_directory"`
	OutputDirectory string `toml:"output_directory"`
	MetadataPath    string `toml:"metadata_path"`
	FfprobeBinary   string `toml:"ffprobe_binary,omitempty"`
	FfmpegBinary    string `toml:"ffmpeg_binary,omitempty"`
}

// Paths holds application directory paths, split into generator and executor
// namespaces. Generator paths are used by lazyam3 CLI; executor paths are
// embedded into generated scripts for the executor to use.
type Paths struct {
	Generator GeneratorPaths    `toml:"generator"`
	Executor  map[string]string `toml:"executor"`
}

// GeneratorInput returns the generator input directory.
func (p Paths) GeneratorInput() string { return p.Generator.InputDirectory }

// GeneratorOutput returns the generator output directory.
func (p Paths) GeneratorOutput() string { return p.Generator.OutputDirectory }

// GeneratorMetadata returns the metadata JSON path.
func (p Paths) GeneratorMetadata() string { return p.Generator.MetadataPath }

// GeneratorFFprobe returns the ffprobe binary path.
func (p Paths) GeneratorFFprobe() string { return p.Generator.FfprobeBinary }

// GeneratorFFmpeg returns the binary lazyam3 runs itself.
func (p Paths) GeneratorFFmpeg() string { return p.Generator.FfmpegBinary }

// ExecutorPath returns an executor path by key.
func (p Paths) ExecutorPath(key string) string { return p.Executor[key] }

type Logging struct {
	Level           string `toml:"level"`
	Path            string `toml:"path"`
	Terminal        bool   `toml:"terminal"`
	Format          string `toml:"format"`           // "json" (default) or "text" — terminal output only
	Color           bool   `toml:"color"`            // colorize level in terminal text output
	FormatText      string `toml:"format_text"`      // text output template; empty falls back to slog.TextHandler
	TimestampFormat string `toml:"timestamp_format"` // Go time layout for {time}; empty uses the default layout
}

func defaultCFG() Config {
	return Config{
		// All paths are obvious placeholders — the user must edit the config
		// file before the effective configuration equals the built-in default.
		Paths: Paths{
			Generator: GeneratorPaths{
				InputDirectory:  "/path/to/lazyam3/input",
				OutputDirectory: "/path/to/lazyam3/output",
				MetadataPath:    "/path/to/lazyam3/metadata.json",
				FfprobeBinary:   "ffprobe",
				FfmpegBinary:    "ffmpeg",
			},
			// Executor defaults mirror buildScriptConfig fallbacks for
			// root = Generator.OutputDirectory — keep them in sync.
			Executor: map[string]string{
				"target":        "/path/to/lazyam3/output/target",
				"buffer":        "/path/to/lazyam3/output",
				"in_progress":   "/path/to/lazyam3/output",
				"done":          "/path/to/lazyam3/output",
				"notifications": "/path/to/lazyam3/output",
				"archive":       "/path/to/lazyam3/output/archive",
			},
		},
		Logger: Logging{
			Level:           "info",
			Path:            "/path/to/lazyam3/lazyam3.log",
			Terminal:        true,
			Format:          "text",
			Color:           true,
			FormatText:      "{time} [{level}] {module}: {message} {attrs}",
			TimestampFormat: "06-01-02 15:04:05.000",
		},
		Storage: Storage{
			Path:           "/path/to/lazyam3/storage.json",
			ErrorStorePath: "/path/to/lazyam3/errors.json",
			StatusPath:     "/path/to/lazyam3/status.json",
		},
		ScriptGeneration: ScriptGeneration{
			Hardsub: HardsubRules{
				Tag:             "Forsirovannye",
				OriginalSize:    "1920x1080",
				FontName:        "Segoe UI",
				FontSize:        19.4,
				PrimaryColour:   "&H00EBEBEB",
				SecondaryColour: "&H000000FF",
				OutlineColour:   "&H00000000",
				BackColour:      "&H80000000",
				Underline:       0,
				StrikeOut:       0,
				ScaleX:          1,
				ScaleY:          1,
				Spacing:         0,
				Angle:           0,
				BorderStyle:     1,
				Outline:         0.5,
				Shadow:          0,
				Alignment:       2,
				MarginL:         5,
				MarginR:         5,
				MarginV:         20,
				Encoding:        1,
			},
			ExternalFfmpegBinary:    "ffmpeg",
			InterlaceScoreThreshold: 50.0,
			InterlaceScanTimeout:    300,
		},
		Pipeline: PipelineConfig{
			DormancyPeriod: 0,
		},
	}
}

// IsDefault reports whether the effective configuration equals the built-in default.
func (c Config) IsDefault() bool {
	return reflect.DeepEqual(c, defaultCFG())
}

func (c Config) Validate() error {
	switch c.Logger.Level {
	case "debug", "info", "warn", "error":
	default:
		return fmt.Errorf("logger.level: invalid value %q (want debug, info, warn or error)", c.Logger.Level)
	}
	if c.Logger.Path == "" {
		return fmt.Errorf("logger.path is required")
	}
	if c.Storage.Path == "" {
		return fmt.Errorf("storage.path is required")
	}
	if c.Storage.ErrorStorePath == "" {
		return fmt.Errorf("storage.error_store_path is required")
	}
	if c.Storage.StatusPath == "" {
		return fmt.Errorf("storage.status_path is required")
	}
	if c.Paths.Generator.InputDirectory == "" {
		return fmt.Errorf("paths.generator.input_directory is required")
	}
	if c.Paths.Generator.OutputDirectory == "" {
		return fmt.Errorf("paths.generator.output_directory is required")
	}
	if c.Paths.Generator.MetadataPath == "" {
		return fmt.Errorf("paths.generator.metadata_path is required")
	}
	for _, key := range requiredExecutorPaths {
		if c.Paths.Executor[key] == "" {
			return fmt.Errorf("paths.executor.%s is required", key)
		}
	}
	return nil
}

func Load(suggestedPath string) (Config, error) {
	cm, err := configmanager.New(APPNAME, defaultCFG(), configmanager.WithFormat(configmanager.TOML))
	if err != nil {
		return Config{}, fmt.Errorf("failed to create configmanager: %w", err)
	}
	var configPath string
	switch suggestedPath {
	case "":
		if err := cm.EnsureLoaded(); err != nil {
			return Config{}, fmt.Errorf("failed to load config: %w", err)
		}
		configPath = cm.Path()
	default:
		if err := cm.DiscoverAndLoad(suggestedPath); err != nil {
			return Config{}, fmt.Errorf("failed to load config: %w", err)
		}
		configPath = suggestedPath
	}
	cfg := cm.Config()
	if cfg.IsDefault() {
		return Config{}, &DefaultConfigError{ConfigPath: configPath}
	}
	return cfg, nil
}
