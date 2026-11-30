=== Go repository scan ===
Path: /home/galdoba/go/src/github.com/Galdoba/lazyam3
Go module: github.com/Galdoba/lazyam3
Module root: .

=== Repository tree ===
lazyam3
├── cmd
│   └── lazyam3
│       └── main.go
├── config
│   └── example.toml
├── doc
│   └── adr
│       ├── 0001-fso-logger-injection.md
│       ├── 0002-storage-timing-done-detection.md
│       ├── 0003-path-module-vs-filepath-module-in-domain.md
│       ├── 0004-pipeline-error-handling-strategy.md
│       ├── 0005-dry-run-behavior-design.md
│       ├── 0006-script-generation-design.md
│       ├── 0007-configuration-loading.md
│       ├── 0008-event-system-design.md
│       ├── 0009-jsonl-append-semantics.md
│       ├── 0010-monotonic-prt-timestamp-generator.md
│       ├── 0011-sequential-pipeline-processing.md
│       ├── 0012-remove-id-from-output-filenames.md
│       ├── 0013-remove-prodid-from-predictoutputs-signature.md
│       ├── 0014-status-writer-interface-location.md
│       ├── 0015-error-log-redirection-through-metadata-sidecar.md
│       ├── 0016-error-store-records-only-renders-with-an-error-log.md
│       ├── 0017-two-naming-families-with-one-outbase-derivation.md
│       ├── 0018-mandatory-writable-paths-fail-fast-at-startup.md
│       ├── 0019-input-name-grammar-owned-by-ingest.md
│       ├── 0020-ingest-carries-stream-facts-it-does-not-validate.md
│       ├── 0021-metadata-carries-product-facts-it-does-not-classify.md
│       └── INDEX.md
├── internal
│   ├── app
│   │   ├── ingest
│   │   │   ├── ingest.go
│   │   │   └── ingest_test.go
│   │   ├── pipeline
│   │   │   ├── config.go
│   │   │   ├── config_test.go
│   │   │   ├── dto.go
│   │   │   ├── pipeline.go
│   │   │   └── pipeline_test.go
│   │   ├── script
│   │   │   ├── build.go
│   │   │   ├── build_e2e_test.go
│   │   │   └── build_test.go
│   │   ├── app.go
│   │   └── app_test.go
│   ├── domain
│   │   ├── callname
│   │   │   ├── translit
│   │   │   │   ├── literals.go
│   │   │   │   ├── options.go
│   │   │   │   └── translit.go
│   │   │   ├── names_input.go
│   │   │   ├── names_input_test.go
│   │   │   ├── names_output.go
│   │   │   ├── names_output_test.go
│   │   │   ├── shared.go
│   │   │   └── shared_test.go
│   │   ├── ingest
│   │   │   ├── extract.go
│   │   │   ├── order.go
│   │   │   ├── order_test.go
│   │   │   ├── parse.go
│   │   │   ├── port.go
│   │   │   ├── stream.go
│   │   │   ├── unit.go
│   │   │   └── unit_test.go
│   │   ├── metadata
│   │   │   ├── port.go
│   │   │   ├── types.go
│   │   │   └── types_test.go
│   │   └── script
│   │       ├── audio.go
│   │       ├── config.go
│   │       ├── naming.go
│   │       ├── port.go
│   │       ├── script.go
│   │       ├── script_test.go
│   │       └── template.go
│   ├── infra
│   │   ├── cache
│   │   │   └── cache.go
│   │   ├── commands
│   │   │   ├── cmd_process.go
│   │   │   ├── root.go
│   │   │   └── root_test.go
│   │   ├── config
│   │   │   ├── config.go
│   │   │   └── config_test.go
│   │   ├── fso
│   │   │   ├── ffprobe.go
│   │   │   ├── ffprobe_test.go
│   │   │   ├── filescanner.go
│   │   │   └── filescanner_test.go
│   │   ├── logging
│   │   │   ├── logger.go
│   │   │   └── logger_test.go
│   │   ├── metadata
│   │   │   ├── repository.go
│   │   │   ├── repository_test.go
│   │   │   ├── types.go
│   │   │   └── types_test.go
│   │   ├── persistence
│   │   │   └── jsonstore
│   │   │       └── jsonstore.go
│   │   └── script
│   │       ├── script.go
│   │       └── script_test.go
│   ├── platform
│   │   ├── clock
│   │   │   └── clock.go
│   │   ├── retry
│   │   │   └── retry.go
│   │   ├── pathbuilder.go
│   │   ├── pathbuilder_test.go
│   │   └── status.go
│   └── presentation
│       └── tui
│           └── tui.go
├── openspec
│   ├── changes
│   │   ├── archive
│   │   │   ├── 2026-11-17-err-file-redirection
│   │   │   │   ├── specs
│   │   │   │   │   ├── execution-signals
│   │   │   │   │   │   └── spec.md
│   │   │   │   │   └── script-generation
│   │   │   │   │       └── spec.md
│   │   │   │   ├── design.md
│   │   │   │   ├── proposal.md
│   │   │   │   └── tasks.md
│   │   │   ├── 2026-11-18-id-extraction-rule
│   │   │   │   ├── specs
│   │   │   │   │   └── product-identity
│   │   │   │   │       └── spec.md
│   │   │   │   ├── design.md
│   │   │   │   ├── proposal.md
│   │   │   │   └── tasks.md
│   │   │   ├── 2026-11-18-remove-unused-ingest-validation
│   │   │   │   ├── design.md
│   │   │   │   ├── proposal.md
│   │   │   │   └── tasks.md
│   │   │   └── 2026-11-18-remove-unused-metadata-kind-predicates
│   │   │       ├── proposal.md
│   │   │       └── tasks.md
│   │   └── main-explicit-root
│   │       ├── specs
│   │       │   └── cli-entrypoint
│   │       │       └── spec.md
│   │       ├── design.md
│   │       ├── proposal.md
│   │       └── tasks.md
│   ├── specs
│   │   ├── execution-signals
│   │   │   └── spec.md
│   │   ├── product-identity
│   │   │   └── spec.md
│   │   └── script-generation
│   │       └── spec.md
│   └── config.yaml
├── scripts
│   ├── asses
│   │   └── main.go
│   ├── find
│   │   └── main.go
│   ├── full_test.sh
│   ├── live_test.sh
│   └── live_test_2.sh
├── target
│   └── coverage
│       └── coverage.out
├── testdata
│   ├── examples
│   │   ├── AS_A_REINCARNATED_ARISTOCRAT_ILL_USE_MY_APPRAISA_S02E001_3S_AA_EPS_XX_0000130_20261015_224646_anylhbab
│   │   │   └── 63506.mp4.txt
│   │   ├── BLACK_CLOVER_S01E041_3S_AA_EPS_XX_0000089_20261013_145101_vaebyzut
│   │   │   └── 63705.mp4.txt
│   │   ├── BLACK_CLOVER_S01E061_3S_AA_EPS_XX_0000111_20261014_201630_udk7cokk
│   │   │   └── 63725.mp4.txt
│   │   ├── BLACK_CLOVER_S01E065_3S_AA_EPS_XX_0000115_20261014_201614_0n9zhcxy
│   │   │   └── 63729.mp4.txt
│   │   ├── JAHMAL_HARVEY_VS_PEDRO_CASTRO_3S_AA_MOV_SPO_18_0000008_20261012_051513_grtkwvik
│   │   │   └── 63580.mp4.txt
│   │   ├── NIA_LISTON_THE_MERCILESS_MAIDEN_S01E002_3S_AA_EPS_XX_0000083_20261011_063145_nxoa2ipb
│   │   │   ├── 63603-rus_Russkii.srt.txt
│   │   │   └── 63603.mp4.txt
│   │   ├── RICARDO_SANDOVAL_VS_SERGIO_MENDOZA_S00E001_3S_AA_MOV_XX_0000009_20261011_045608_t5tixc65
│   │   │   └── 63577.mp4.txt
│   │   ├── TOUGEN_ANKI_SPECIAL_RECAP_KYOTO_ARC_S00E001_3S_AA_MOV_XX_0000004_20260930_165433_shpa2r03
│   │   │   ├── 63597-rus_Russkii.srt.txt
│   │   │   ├── 63597-rus_Russkii_Forsirovannye.srt.txt
│   │   │   └── 63597.mp4.txt
│   │   ├── TREASURE_ISLAND_S01E001_3S_AA_EPS_XX_0000085_20261014_130400_monr1kbn
│   │   │   ├── 63936-rus_Russkii.srt.txt
│   │   │   └── 63936.mp4.txt
│   │   ├── hardsub-with-subtitle
│   │   │   ├── 12254-rus_Russkii.srt
│   │   │   ├── 12254-rus_Russkii_Forsirovannye.srt
│   │   │   └── 12254.mp4
│   │   ├── script_example.txt
│   │   └── working_script_example.txt
│   ├── synthetic
│   │   ├── bad-name-2
│   │   │   ├── id_is_03_in_srt_as_well.srt
│   │   │   └── id_is_03_video.mp4
│   │   ├── bad-name
│   │   │   ├── no_id_in_srt_as_well.srt
│   │   │   └── no_id_in_video.mp4
│   │   ├── embedded-sub
│   │   │   └── 63580.mp4
│   │   ├── hardsub-with-subtitle
│   │   │   ├── 12254-rus_Russkii.srt
│   │   │   ├── 12254-rus_Russkii_Forsirovannye.srt
│   │   │   └── 12254.mp4
│   │   ├── multi-audio
│   │   │   └── 26360.mp4
│   │   ├── multi-lang-audio
│   │   │   ├── 12187-eng.srt
│   │   │   └── 12187.mp4
│   │   ├── simple-unit
│   │   │   └── 63574.mp4
│   │   ├── with-non-media
│   │   │   ├── 65002.mp4
│   │   │   └── something-unrelated.md
│   │   └── with-subtitles
│   │       ├── 65003-eng.srt
│   │       └── 65003.mp4
│   ├── GOST_7.75—97.pdf
│   └── metadata.json
├── AGENTS.md
├── LICENSE
├── go.mod
├── go.sum
├── graph.md
├── scan.sh
└── urfave_boot_tips.md

=== Packages ===
Package: cmd/lazyam3
Import path: github.com/Galdoba/lazyam3/cmd/lazyam3
Package name: main
Comment: (none)
Exported declarations:
  (none)

Package: internal/app
Import path: github.com/Galdoba/lazyam3/internal/app
Package name: app
Comment: (none)
Exported declarations:
  type AppModules struct
  func New() *AppModules
  func (m *AppModules) Init(configPath string) error
  func (m *AppModules) Cache() *cache.Cache
  func (m *AppModules) Store() (*jsonstore.Store, error)
  func (m *AppModules) ErrorStore() (*jsonstore.Store, error)
  func (m *AppModules) EnsureStatusFile() error
  func (m *AppModules) Shutdown() error

Package: internal/app/ingest
Import path: github.com/Galdoba/lazyam3/internal/app/ingest
Package name: ingest
Comment: (none)
Exported declarations:
  type Ingest struct
  func New(ffprobeBinaryPath string, logger *logging.Logger) *Ingest
  func (ing *Ingest) Ingest(dir string) (ingest.MediaUnit, error)

Package: internal/app/pipeline
Import path: github.com/Galdoba/lazyam3/internal/app/pipeline
Package name: pipeline
Comment: (none)
Exported declarations:
  func EnsureEnvDirs(root string) error
  func HardsubRulesToDomain(r config.HardsubRules) script.HarsubConfig
  type Options struct
  type PipelineEvent struct
  type RunOutput struct
  EventUnitDone   EventType = "unit_done"
  EventUnitFailed EventType = "unit_failed"
  EventScanDone   EventType = "scan_done"
  type Pipeline struct
  func NewPipeline(opts Options) *Pipeline
  func (p *Pipeline) Run(ctx context.Context) (RunOutput, error)
  func (p *Pipeline) RunOnce(ctx context.Context) (RunOutput, error)
  type StatusReport struct

Package: internal/app/script
Import path: github.com/Galdoba/lazyam3/internal/app/script
Package name: script
Comment: (none)
Exported declarations:
  func Build(logger *logging.Logger, ctx context.Context, config script.ScriptConfig, renderer script.Renderer) error

Package: internal/domain/callname
Import path: github.com/Galdoba/lazyam3/internal/domain/callname
Package name: callname
Comment: (none)
Exported declarations:
  type ScriptInput struct
  func (si ScriptInput) String() string
  func BuildInputName(product metadata.Product, originalFilename, timestamp string) (ScriptInput, error)
  func BuildInputNames(product metadata.Product, filenames []string, timestamp string) (map[string]string, error)
  type PredictedOutput struct
  func PredictOutputs(product metadata.Product, unit ingest.MediaUnit, targetRoot, hardsubTag string) []PredictedOutput
  func PredictScriptName(product metadata.Product, unit ingest.MediaUnit, targetRoot, hardsubTag, timestamp string) string
  func NewPRT() string

Package: internal/domain/callname/translit
Import path: github.com/Galdoba/lazyam3/internal/domain/callname/translit
Package name: translit
Comment: (none)
Exported declarations:
  func KeepRegister() TranslitterOption
  func RegisterLow() TranslitterOption
  func RegisterHigh() TranslitterOption
  func KeepUnderscoreRepetitions() TranslitterOption
  func Short_SE_Form() TranslitterOption
  func String(input string, options ...TranslitterOption) string
  func RenamingVariants(input string, options ...TranslitterOption) []string
  func RenamingBlocks(input string, options ...TranslitterOption) []string

Package: internal/domain/ingest
Import path: github.com/Galdoba/lazyam3/internal/domain/ingest
Package name: ingest
Comment: (none)
Exported declarations:
  type StreamInput struct
  type StreamJSON struct
  type StreamTags struct
  type Disp struct
  StreamKindVideo    StreamKind = "video"
  StreamKindAudio    StreamKind = "audio"
  StreamKindSubtitle StreamKind = "subtitle"
  StreamKindData     StreamKind = "data"
  type Rational struct
  LayoutMono       Layout = "mono"
  LayoutStereo     Layout = "stereo"
  LayoutSurround51 Layout = "5.1"
  LayoutSurround71 Layout = "7.1"
  type Stream struct
  type MediaUnit struct
  func NewMediaUnit(data map[string][]byte) (MediaUnit, error)

Package: internal/domain/metadata
Import path: github.com/Galdoba/lazyam3/internal/domain/metadata
Package name: metadata
Comment: (none)
Exported declarations:
  type Product struct
  KindMovie         Kind = "movie"
  KindMovieEpisode  Kind = "movie.episode"
  KindSeries        Kind = "series"
  KindSeason        Kind = "series.season"
  KindSeriesEpisode Kind = "series.season.episode"

Package: internal/domain/script
Import path: github.com/Galdoba/lazyam3/internal/domain/script
Package name: script
Comment: (none)
Exported declarations:
  type ScriptConfig struct
  type HarsubConfig struct
  func (h HarsubConfig) FilterString() string
  type Environment struct
  type StreamSelection struct
  type Script struct
  func BuildScript(cfg ScriptConfig) (Script, error)

Package: internal/infra/cache
Import path: github.com/Galdoba/lazyam3/internal/infra/cache
Package name: cache
Comment: (none)
Exported declarations:
  type Cache struct
  func New() *Cache
  func (c *Cache) Get(key string) (any, bool)
  func (c *Cache) Set(key string, value any)
  func (c *Cache) Delete(key string)
  func (c *Cache) Clear()
  func (c *Cache) Len() int
  func (c *Cache) Close() error

Package: internal/infra/commands
Import path: github.com/Galdoba/lazyam3/internal/infra/commands
Package name: commands
Comment: (none)
Exported declarations:
  func CMDProcess(modules *app.AppModules) *cli.Command
  func Root() *cli.Command

Package: internal/infra/config
Import path: github.com/Galdoba/lazyam3/internal/infra/config
Package name: config
Comment: (none)
Exported declarations:
  APPNAME = "lazyam3"
  type DefaultConfigError struct
  func (e *DefaultConfigError) Error() string
  func (e *DefaultConfigError) Unwrap() error
  type Config struct
  type ScriptGeneration struct
  type HardsubRules struct
  type Storage struct
  type PipelineConfig struct
  type GeneratorPaths struct
  type Paths struct
  func (p Paths) GeneratorInput() string
  func (p Paths) GeneratorOutput() string
  func (p Paths) GeneratorMetadata() string
  func (p Paths) GeneratorFFprobe() string
  func (p Paths) ExecutorPath(key string) string
  type Logging struct
  func (c Config) IsDefault() bool
  func (c Config) Validate() error
  func Load(suggestedPath string) (Config, error)

Package: internal/infra/fso
Import path: github.com/Galdoba/lazyam3/internal/infra/fso
Package name: fso
Comment: (none)
Exported declarations:
  type Prober struct
  func NewProber(binPath string, logger *logging.Logger) *Prober
  func (p *Prober) ProbeFile(filePath string) (json.RawMessage, error)
  type FileEntry struct
  type Directory struct
  type Snapshot struct
  type Options struct
  func DefaultOptions() *Options
  func Scan(root string, opts *Options) (*Snapshot, error)
  func (s *Snapshot) File(path string) (*FileEntry, bool)
  func (s *Snapshot) Dir(path string) (*Directory, bool)
  func (s *Snapshot) FilesIn(path string) []*FileEntry
  func (s *Snapshot) FilesRecursive(path string) []*FileEntry
  func (s *Snapshot) Filter(pred func(*FileEntry) bool) []*FileEntry
  func (s *Snapshot) NotWritable() []*FileEntry
  func (s *Snapshot) WithError() []*FileEntry
  func (s *Snapshot) TopDirsAllFilesWritable() []*Directory
  func (s *Snapshot) Sanitize() error

Package: internal/infra/logging
Import path: github.com/Galdoba/lazyam3/internal/infra/logging
Package name: logging
Comment: (none)
Exported declarations:
  type Logger struct
  func NewLogger(cfg config.Logging) (*Logger, error)
  func (l *Logger) Debug(msg string, args ...any)
  func (l *Logger) Info(msg string, args ...any)
  func (l *Logger) Warn(msg string, args ...any)
  func (l *Logger) Error(msg string, args ...any)
  func (l *Logger) Errorf(format string, args ...any) error
  func (l *Logger) With(args ...any) *Logger
  func (l *Logger) Group(name string) *Logger
  func (l *Logger) Slog() *slog.Logger
  func (l *Logger) Close() error
  func (cw *colorLevelWriter) Write(p []byte) (int, error)
  func (h *customTextHandler) Enabled(_ context.Context, l slog.Level) bool
  func (h *customTextHandler) Handle(_ context.Context, r slog.Record) error
  func (h *customTextHandler) WithAttrs(attrs []slog.Attr) slog.Handler
  func (h *customTextHandler) WithGroup(name string) slog.Handler
  func (h *multiHandler) Enabled(ctx context.Context, lvl slog.Level) bool
  func (h *multiHandler) Handle(ctx context.Context, r slog.Record) error
  func (h *multiHandler) WithAttrs(attrs []slog.Attr) slog.Handler
  func (h *multiHandler) WithGroup(name string) slog.Handler

Package: internal/infra/metadata
Import path: github.com/Galdoba/lazyam3/internal/infra/metadata
Package name: metadata
Comment: (none)
Exported declarations:
  type Repository struct
  func New(logger *logging.Logger, path string) (*Repository, error)
  func (r *Repository) Reload() (bool, error)
  func (r *Repository) FindByID(id int64) (*mdomain.Product, error)
  type Root struct
  type MoviesItem struct
  type EpisodesItem struct
  type PersonsItem struct
  type SeriesItem struct
  type SeasonsItem struct
  WithDescendants    Descendants = true
  WithoutDescendants Descendants = false
  type Found struct
  func LoadRoot(path string) (*Root, error)
  func (r *Root) FindByID(id int64, d Descendants) (*Found, bool)
  func FoundToProduct(f *Found) *mdomain.Product

Package: internal/infra/persistence/jsonstore
Import path: github.com/Galdoba/lazyam3/internal/infra/persistence/jsonstore
Package name: jsonstore
Comment: (none)
Exported declarations:
  type Store struct
  func New(path string, logger *logging.Logger) (*Store, error)
  func (s *Store) Set(_ string, value any) error
  func (s *Store) Close() error

Package: internal/infra/script
Import path: github.com/Galdoba/lazyam3/internal/infra/script
Package name: script
Comment: (none)
Exported declarations:
  const DefaultMode os.FileMode = 0o755
  type Renderer struct
  func WithMode(m os.FileMode) Option
  func WithLogger(l *logging.Logger) Option
  func New(opts ...Option) *Renderer
  func (r *Renderer) Render(sc dscript.Script) error

Package: internal/platform
Import path: github.com/Galdoba/lazyam3/internal/platform
Package name: platform
Comment: (none)
Exported declarations:
  type PathBuilder struct
  func (b PathBuilder) IsEmpty() bool
  func NewPathBuilder(root string) PathBuilder
  func (b PathBuilder) Canonical(components ...string) string
  type StdStatusWriter struct
  func NewStatusWriter() StdStatusWriter
  func (w StdStatusWriter) Write(status string)

Package: internal/platform/clock
Import path: github.com/Galdoba/lazyam3/internal/platform/clock
Package name: clock
Comment: (none)
Exported declarations:
  type RealClock struct
  func (RealClock) Now() time.Time
  func (RealClock) Since(t time.Time) time.Duration
  func (RealClock) After(d time.Duration) <-chan time.Time
  func (RealClock) Ticker(d time.Duration) *Ticker
  type Ticker struct
  func (t *Ticker) C() <-chan time.Time
  func (t *Ticker) Stop()
  func (t *Ticker) Reset(d time.Duration)

Package: internal/platform/retry
Import path: github.com/Galdoba/lazyam3/internal/platform/retry
Package name: retry
Comment: (none)
Exported declarations:
  type Config struct
  func DefaultConfig() Config
  type Executor struct
  func (e *Executor) Do(fn func() error) error

Package: internal/presentation/tui
Import path: github.com/Galdoba/lazyam3/internal/presentation/tui
Package name: tui
Comment: (none)
Exported declarations:
  type Model struct
  func NewModel(title string, items []string) Model
  func (m Model) Init() tea.Cmd
  func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd)
  func (m Model) View() tea.View
  func (m Model) Selected() string
  func (m Model) Cursor() int
  func (m Model) Quit() bool
  func Run(m Model) (Model, error)

Package: scripts/asses
Import path: github.com/Galdoba/lazyam3/scripts/asses
Package name: main
Comment: (none)
Exported declarations:
  type JSONDecodeError struct
  func (e *JSONDecodeError) Error() string
  func (e *JSONDecodeError) Unwrap() error
  func DecodeJSONBytes(data []byte, v any) error

Package: scripts/find
Import path: github.com/Galdoba/lazyam3/scripts/find
Package name: main
Comment: (none)
Exported declarations:
  (none)

=== Dependencies ===
Package cmd/lazyam3 imports:
  context
  errors
  github.com/Galdoba/lazyam3/internal/infra/commands
  github.com/urfave/cli/v3
  os
  os/signal
  syscall
Package internal/app imports:
  errors
  fmt
  github.com/Galdoba/lazyam3/internal/infra/cache
  github.com/Galdoba/lazyam3/internal/infra/config
  github.com/Galdoba/lazyam3/internal/infra/logging
  github.com/Galdoba/lazyam3/internal/infra/persistence/jsonstore
  os
  sync
Package internal/app/ingest imports:
  github.com/Galdoba/lazyam3/internal/domain/ingest
  github.com/Galdoba/lazyam3/internal/infra/fso
  github.com/Galdoba/lazyam3/internal/infra/logging
  os
  path/filepath
  strings
Package internal/app/pipeline imports:
  context
  encoding/json
  errors
  fmt
  github.com/Galdoba/lazyam3/internal/app/script
  github.com/Galdoba/lazyam3/internal/domain/callname
  github.com/Galdoba/lazyam3/internal/domain/ingest
  github.com/Galdoba/lazyam3/internal/domain/metadata
  github.com/Galdoba/lazyam3/internal/domain/script
  github.com/Galdoba/lazyam3/internal/infra/config
  github.com/Galdoba/lazyam3/internal/infra/fso
  github.com/Galdoba/lazyam3/internal/infra/logging
  github.com/Galdoba/lazyam3/internal/infra/metadata
  github.com/Galdoba/lazyam3/internal/infra/persistence/jsonstore
  github.com/Galdoba/lazyam3/internal/platform
  os
  path
  path/filepath
  slices
  strings
  sync
  time
Package internal/app/script imports:
  context
  fmt
  github.com/Galdoba/lazyam3/internal/domain/script
  github.com/Galdoba/lazyam3/internal/infra/logging
Package internal/domain/callname imports:
  fmt
  github.com/Galdoba/lazyam3/internal/domain/callname/translit
  github.com/Galdoba/lazyam3/internal/domain/ingest
  github.com/Galdoba/lazyam3/internal/domain/metadata
  path
  path/filepath
  regexp
  slices
  strings
  time
Package internal/domain/callname/translit imports:
  fmt
  regexp
  strings
Package internal/domain/ingest imports:
  encoding/json
  fmt
  slices
  strconv
  strings
Package internal/domain/metadata imports:
  (none)
Package internal/domain/script imports:
  fmt
  github.com/Galdoba/lazyam3/internal/domain/callname
  github.com/Galdoba/lazyam3/internal/domain/ingest
  github.com/Galdoba/lazyam3/internal/domain/metadata
  path
  regexp
  slices
  strings
Package internal/infra/cache imports:
  sync
Package internal/infra/commands imports:
  context
  errors
  fmt
  github.com/Galdoba/lazyam3/internal/app
  github.com/Galdoba/lazyam3/internal/app/ingest
  github.com/Galdoba/lazyam3/internal/app/pipeline
  github.com/Galdoba/lazyam3/internal/infra/metadata
  github.com/Galdoba/lazyam3/internal/infra/script
  github.com/Galdoba/lazyam3/internal/platform
  github.com/urfave/cli/v3
  time
Package internal/infra/config imports:
  errors
  fmt
  github.com/Galdoba/appcontext/configmanager
  reflect
  strings
Package internal/infra/fso imports:
  bytes
  encoding/json
  fmt
  github.com/Galdoba/lazyam3/internal/infra/logging
  os
  os/exec
  path/filepath
  sort
  time
Package internal/infra/logging imports:
  context
  errors
  fmt
  github.com/Galdoba/lazyam3/internal/infra/config
  io
  log/slog
  os
  regexp
  strconv
  strings
Package internal/infra/metadata imports:
  encoding/json
  errors
  fmt
  github.com/Galdoba/lazyam3/internal/domain/metadata
  github.com/Galdoba/lazyam3/internal/infra/logging
  os
  sync
  time
Package internal/infra/persistence/jsonstore imports:
  encoding/json
  fmt
  github.com/Galdoba/lazyam3/internal/infra/logging
  os
  sync
Package internal/infra/script imports:
  fmt
  github.com/Galdoba/lazyam3/internal/domain/script
  github.com/Galdoba/lazyam3/internal/infra/logging
  os
  path/filepath
Package internal/platform imports:
  fmt
  os
  path
  path/filepath
  strings
Package internal/platform/clock imports:
  time
Package internal/platform/retry imports:
  time
Package internal/presentation/tui imports:
  charm.land/bubbletea/v2
  fmt
  strings
Package scripts/asses imports:
  bufio
  bytes
  encoding/json
  errors
  flag
  fmt
  github.com/Galdoba/lazyam3/internal/infra/metadata
  github.com/tidwall/gjson
  io
  os
  sort
  strconv
  strings
Package scripts/find imports:
  encoding/json
  flag
  fmt
  github.com/Galdoba/lazyam3/internal/infra/metadata
  log
  os

```mermaid
flowchart TD
  p0["cmd/lazyam3"]
  p1["internal/app"]
  p2["internal/app/ingest"]
  p3["internal/app/pipeline"]
  p4["internal/app/script"]
  p5["internal/domain/callname"]
  p6["internal/domain/callname/translit"]
  p7["internal/domain/ingest"]
  p8["internal/domain/metadata"]
  p9["internal/domain/script"]
  p10["internal/infra/cache"]
  p11["internal/infra/commands"]
  p12["internal/infra/config"]
  p13["internal/infra/fso"]
  p14["internal/infra/logging"]
  p15["internal/infra/metadata"]
  p16["internal/infra/persistence/jsonstore"]
  p17["internal/infra/script"]
  p18["internal/platform"]
  p19["internal/platform/clock"]
  p20["internal/platform/retry"]
  p21["internal/presentation/tui"]
  p22["scripts/asses"]
  p23["scripts/find"]
  p0 --> p11
  p1 --> p10
  p1 --> p12
  p1 --> p14
  p1 --> p16
  p2 --> p7
  p2 --> p13
  p2 --> p14
  p3 --> p4
  p3 --> p5
  p3 --> p7
  p3 --> p8
  p3 --> p9
  p3 --> p12
  p3 --> p13
  p3 --> p14
  p3 --> p15
  p3 --> p16
  p3 --> p18
  p4 --> p9
  p4 --> p14
  p5 --> p6
  p5 --> p7
  p5 --> p8
  p9 --> p5
  p9 --> p7
  p9 --> p8
  p11 --> p1
  p11 --> p2
  p11 --> p3
  p11 --> p15
  p11 --> p17
  p11 --> p18
  p13 --> p14
  p14 --> p12
  p15 --> p8
  p15 --> p14
  p16 --> p14
  p17 --> p9
  p17 --> p14
  p22 --> p15
  p23 --> p15

```
