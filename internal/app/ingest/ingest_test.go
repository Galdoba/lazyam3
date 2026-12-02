package ingest

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	ingest "github.com/Galdoba/lazyam3/internal/domain/ingest"
	"github.com/Galdoba/lazyam3/internal/infra/config"
	"github.com/Galdoba/lazyam3/internal/infra/logging"
)

// fakeAnalyzer stands in for the analysis port and records what it was asked to
// measure.
type fakeAnalyzer struct {
	fact  ingest.Interlace
	err   error
	paths []string
	facts []ingest.Interlace
}

func (f *fakeAnalyzer) Analyze(_ context.Context, path string) (ingest.Interlace, error) {
	f.paths = append(f.paths, path)
	if f.err != nil {
		return ingest.Interlace{}, f.err
	}
	fact := f.fact
	if len(f.facts) > 0 {
		fact = f.facts[0]
		f.facts = f.facts[1:]
	}
	fact.File = path
	return fact, nil
}

func ffprobeOrSkip(t *testing.T) string {
	t.Helper()
	if _, err := os.Stat("/usr/bin/ffprobe"); err != nil {
		t.Skip("ffprobe not installed")
	}
	return "/usr/bin/ffprobe"
}

func fixtureDir(t *testing.T) string {
	t.Helper()
	fixture := "simple-unit"
	dir := filepath.Join("..", "..", "..", "testdata", "synthetic", fixture)
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		t.Skipf("synthetic fixture %q not available", fixture)
	}
	return dir
}

func TestIngest_RealFiles(t *testing.T) {
	testDataDir := filepath.Join("..", "..", "..", "testdata", "examples", "AS_A_REINCARNATED_ARISTOCRAT_ILL_USE_MY_APPRAISA_S02E001_3S_AA_EPS_XX_0000130_20261015_224646_anylhbab")

	if _, err := os.Stat(testDataDir); os.IsNotExist(err) {
		t.Skip("testdata not available")
	}

	ing := New(ffprobeOrSkip(t), &fakeAnalyzer{}, nil)
	mu, err := ing.Ingest(context.Background(), testDataDir)
	if err != nil {
		t.Fatalf("Ingest() error: %v", err)
	}

	if mu.ID != 63506 {
		t.Errorf("ID = %d, want 63506", mu.ID)
	}

	if len(mu.Filenames) == 0 {
		t.Error("Expected at least one filename")
	}

	if len(mu.Streams) == 0 {
		t.Error("Expected at least one stream")
	}

	hasVideo := false
	for _, s := range mu.Streams {
		if s.Kind == ingest.StreamKindVideo {
			hasVideo = true
			break
		}
	}
	if !hasVideo {
		t.Error("Expected at least one video stream")
	}
}

func TestIngest_FixtureIdentity(t *testing.T) {
	syntheticDir := filepath.Join("..", "..", "..", "testdata", "synthetic")
	_, err := os.Stat(syntheticDir)
	if os.IsNotExist(err) {
		t.Skip("synthetic testdata not available")
	}

	wantIDs := map[string]int64{
		"bad-name":              0,
		"bad-name-2":            0,
		"embedded-sub":          63580,
		"hardsub-with-subtitle": 12254,
		"interlaced-unit":       63590,
		"multi-audio":           26360,
		"multi-lang-audio":      12187,
		"simple-unit":           63574,
		"with-non-media":        65002,
		"with-subtitles":        65003,
	}

	entries, err := os.ReadDir(syntheticDir)
	if err != nil {
		t.Fatalf("ReadDir error: %v", err)
	}

	ing := New(ffprobeOrSkip(t), &fakeAnalyzer{}, nil)

	for _, dir := range entries {
		if !dir.IsDir() {
			continue
		}
		t.Run(dir.Name(), func(t *testing.T) {
			mu, err := ing.Ingest(context.Background(), filepath.Join(syntheticDir, dir.Name()))
			if err != nil {
				t.Fatalf("Ingest() error: %v", err)
			}

			hasVideo := false
			for _, s := range mu.Streams {
				if s.Kind == ingest.StreamKindVideo {
					hasVideo = true
					break
				}
			}
			if !hasVideo {
				t.Error("Expected at least one video stream")
			}

			wantID, ok := wantIDs[dir.Name()]
			if !ok {
				t.Fatalf("no expected identity for fixture %q", dir.Name())
			}
			if mu.ID != wantID {
				t.Errorf("ID = %d, want %d", mu.ID, wantID)
			}
			if (mu.ID == 0) != mu.Synthetic {
				t.Errorf("Synthetic = %v, want %v for ID %d", mu.Synthetic, mu.ID == 0, mu.ID)
			}

			if len(mu.Filenames) == 0 {
				t.Error("Expected at least one filename")
			}
		})
	}
}

func TestIngest_NonMediaFilesSkipped(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "ingest-nonmedia-")
	if err != nil {
		t.Fatalf("MkdirTemp error: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	syntheticDir := filepath.Join("..", "..", "..", "testdata", "synthetic")
	entries, err := os.ReadDir(syntheticDir)
	if err != nil {
		t.Fatalf("ReadDir error: %v", err)
	}

	srcMp4 := ""
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if strings.HasSuffix(strings.ToLower(e.Name()), ".mp4") || strings.HasSuffix(strings.ToLower(e.Name()), ".mkv") || strings.HasSuffix(strings.ToLower(e.Name()), ".avi") {
			srcMp4 = filepath.Join(syntheticDir, e.Name())
			break
		}
	}
	if srcMp4 == "" {
		t.Skip("no synthetic media file available")
	}

	data, err := os.ReadFile(srcMp4)
	if err != nil {
		t.Fatalf("read media error: %v", err)
	}
	if err := os.WriteFile(filepath.Join(tmpDir, "movie.mp4"), data, 0o644); err != nil {
		t.Fatalf("write media error: %v", err)
	}
	if err := os.WriteFile(filepath.Join(tmpDir, "README.txt"), []byte("some text"), 0o644); err != nil {
		t.Fatalf("write readme error: %v", err)
	}
	if err := os.WriteFile(filepath.Join(tmpDir, "notes.log"), []byte("log line"), 0o644); err != nil {
		t.Fatalf("write log error: %v", err)
	}

	an := &fakeAnalyzer{}
	ing := New(ffprobeOrSkip(t), an, nil)
	mu, err := ing.Ingest(context.Background(), tmpDir)
	if err != nil {
		t.Fatalf("Ingest() error: %v", err)
	}

	hasVideo := false
	for _, s := range mu.Streams {
		if s.Kind == ingest.StreamKindVideo {
			hasVideo = true
			break
		}
	}
	if !hasVideo {
		t.Error("Expected at least one video stream")
	}

	if mu.ID != 0 {
		t.Errorf("ID = %d, want 0 for a name that carries no claim", mu.ID)
	}
	if !mu.Synthetic {
		t.Error("Synthetic = false, want true for an unidentified unit")
	}
}

// The unit's fact comes from the pass over its media file, which is the first
// ordered unit file.
func TestIngest_CarriesFactForMeasuredFile(t *testing.T) {
	dir := fixtureDir(t)
	an := &fakeAnalyzer{fact: ingest.Interlace{Score: 62.5, Decided: 25, Total: 40}}
	ing := New(ffprobeOrSkip(t), an, nil)

	mu, err := ing.Ingest(context.Background(), dir)
	if err != nil {
		t.Fatalf("Ingest() error: %v", err)
	}

	if len(an.paths) != 1 {
		t.Fatalf("expected exactly one measurement pass, got %v", an.paths)
	}
	if want := filepath.Join(dir, mu.Filenames[0]); an.paths[0] != want {
		t.Errorf("measured %q, want the unit media file %q", an.paths[0], want)
	}
	if mu.Interlace.File != an.paths[0] {
		t.Errorf("fact names %q, want the file it measured %q", mu.Interlace.File, an.paths[0])
	}
	if mu.Interlace.Reason != "" {
		t.Errorf("expected a measurement with no reason, got %q", mu.Interlace.Reason)
	}
	if mu.Interlace.Score != 62.5 || mu.Interlace.Decided != 25 || mu.Interlace.Total != 40 {
		t.Errorf("fact was not carried on the unit, got %+v", mu.Interlace)
	}
}

// A run that produced no measurement is data on the fact, not a failed unit.
func TestIngest_AnalysisFailureKeepsTheUnitProcessed(t *testing.T) {
	dir := fixtureDir(t)
	reason := errors.New("run decided fewer frames than the confidence share 0.5")
	an := &fakeAnalyzer{err: reason}
	ing := New(ffprobeOrSkip(t), an, nil)

	mu, err := ing.Ingest(context.Background(), dir)
	if err != nil {
		t.Fatalf("expected the unit to survive an analysis failure, got %v", err)
	}
	if mu.ID != 63574 || len(mu.Filenames) == 0 {
		t.Errorf("unit was not organized as before, got %+v", mu)
	}
	if mu.Interlace.Reason != reason.Error() {
		t.Errorf("fact reason = %q, want the failure to be carried as data", mu.Interlace.Reason)
	}
	if mu.Interlace.Score != 0 || mu.Interlace.Decided != 0 || mu.Interlace.Total != 0 {
		t.Errorf("expected no measurement behind the reason, got %+v", mu.Interlace)
	}
}

// The failed pass is reported as a warning naming the file, and the file gets no
// error line.
func TestIngest_AnalysisFailureLogsWarningForTheFile(t *testing.T) {
	dir := fixtureDir(t)
	logPath := filepath.Join(t.TempDir(), "processing.log")
	logger, err := logging.NewLogger(config.Logging{Path: logPath, Level: "warn"})
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}
	defer logger.Close()

	reason := errors.New("run decided fewer frames than the confidence share 0.5")
	an := &fakeAnalyzer{err: reason}
	ing := New(ffprobeOrSkip(t), an, logger)
	if _, err := ing.Ingest(context.Background(), dir); err != nil {
		t.Fatalf("Ingest() error: %v", err)
	}

	data, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("read log: %v", err)
	}
	logged := string(data)
	if !strings.Contains(logged, `"level":"WARN"`) || !strings.Contains(logged, "interlace analysis failed") {
		t.Errorf("expected a warning for the failed pass, got %q", logged)
	}
	if len(an.paths) != 1 || !strings.Contains(logged, an.paths[0]) || !strings.Contains(logged, "confidence share") {
		t.Errorf("expected the warning to name the file and the reason, got %q", logged)
	}
	if strings.Contains(logged, `"level":"ERROR"`) {
		t.Errorf("expected no error line for a handled file, got %q", logged)
	}
}

// A pass stopped by its time limit leaves the file recorded as not measured.
func TestIngest_AnalysisTimeoutRecordsTheFileAsUnmeasured(t *testing.T) {
	dir := fixtureDir(t)
	an := &fakeAnalyzer{err: context.DeadlineExceeded}
	ing := New(ffprobeOrSkip(t), an, nil)

	mu, err := ing.Ingest(context.Background(), dir)
	if err != nil {
		t.Fatalf("expected the unit to survive a timed-out pass, got %v", err)
	}
	if mu.Interlace.Reason != context.DeadlineExceeded.Error() {
		t.Errorf("fact reason = %q, want the timeout", mu.Interlace.Reason)
	}
	if mu.Interlace.Score != 0 || mu.Interlace.Decided != 0 || mu.Interlace.Total != 0 {
		t.Errorf("expected no measurement behind the timeout, got %+v", mu.Interlace)
	}
}

// Nothing is kept between runs, so the same content in two units is measured
// twice and each fact comes from its own pass.
func TestIngest_SameContentIsMeasuredOncePerUnit(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(fixtureDir(t), "63574.mp4"))
	if err != nil {
		t.Fatalf("read fixture content: %v", err)
	}

	an := &fakeAnalyzer{facts: []ingest.Interlace{{Score: 70}, {Score: 30}}}
	ing := New(ffprobeOrSkip(t), an, nil)

	scores := make([]float64, 0, 2)
	for range 2 {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "63574.mp4"), data, 0o644); err != nil {
			t.Fatalf("write unit file: %v", err)
		}
		mu, err := ing.Ingest(context.Background(), dir)
		if err != nil {
			t.Fatalf("Ingest() error: %v", err)
		}
		scores = append(scores, mu.Interlace.Score)
	}

	if len(an.paths) != 2 {
		t.Errorf("expected one pass per unit, got %v", an.paths)
	}
	if len(scores) != 2 || scores[0] == scores[1] {
		t.Errorf("expected each unit to hold its own measurement, got %v", scores)
	}
}

// A unit with nothing to measure is recorded as unmeasured instead of measured
// with a zero.
func TestIngest_SidecarOnlyUnitIsNotMeasured(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "subtitles.srt"), []byte("1\n00:00:01,000 --> 00:00:02,000\nhello\n"), 0o644); err != nil {
		t.Fatalf("write sidecar: %v", err)
	}

	an := &fakeAnalyzer{}
	ing := New(ffprobeOrSkip(t), an, nil)
	mu, err := ing.Ingest(context.Background(), dir)
	if err != nil {
		t.Fatalf("Ingest() error: %v", err)
	}
	if len(an.paths) != 0 {
		t.Errorf("expected no measurement pass for a sidecar-only unit, got %v", an.paths)
	}
	if mu.Interlace.Reason == "" {
		t.Errorf("expected the unit to be recorded as unmeasured, got %+v", mu.Interlace)
	}
}
