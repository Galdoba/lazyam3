package idet

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// longRun gates the test that needs a fixture long enough for several progress
// updates, which costs a full encode and decode on every run.
var longRun = flag.Bool("long-run", false, "run the long fixture test over a two minute file")

// ffmpegOrSkip returns the ffmpeg binary, skipping the test when it is missing so
// the gate does not fail on a machine without it.
func ffmpegOrSkip(t *testing.T) string {
	t.Helper()
	p, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skipf("ffmpeg not installed: %v", err)
	}
	return p
}

// lavfiFixture writes a fixture built from a lavfi source into the test's own
// directory, which is removed with the test, and skips when ffmpeg cannot build
// it. No fixture file is ever carried in the repository.
func lavfiFixture(t *testing.T, source, name string) string {
	t.Helper()
	binary := ffmpegOrSkip(t)
	dir := t.TempDir()
	out := filepath.Join(dir, name)
	cmd := exec.Command(binary, "-hide_banner", "-loglevel", "error", "-y",
		"-f", "lavfi", "-i", source, "-c:v", "libx264", "-pix_fmt", "yuv420p", out)
	if err := cmd.Run(); err != nil {
		t.Skipf("cannot build %s fixture: %v", name, err)
	}
	if got := filepath.Dir(out); got != dir {
		t.Errorf("fixture %q was written outside the test directory %q", out, dir)
	}
	return out
}

// The tests generate what they need, so the package directory holds no fixtures.
func TestNoFixtureFilesInThePackage(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("read package directory: %v", err)
	}
	for _, e := range entries {
		switch filepath.Ext(e.Name()) {
		case ".mkv", ".mp4", ".mov", ".avi":
			t.Errorf("fixture file %q left in the package directory", e.Name())
		}
	}
}

// A generated testsrc2 fixture is decided as interlaced, so the measurement comes
// from a run and not from a declared field order.
func TestAnalyze_ReportsMeasurementFromGeneratedFixture(t *testing.T) {
	path := lavfiFixture(t, "testsrc2=size=128x128:rate=25:duration=3", "interlaced.mkv")

	fact, err := (&Detector{}).Analyze(context.Background(), path)
	if err != nil {
		t.Fatalf("Analyze failed: %v", err)
	}
	if fact.File != path {
		t.Errorf("expected the fact to name the file it measured, got %q", fact.File)
	}
	if fact.Reason != "" {
		t.Errorf("expected a measurement with no reason, got %q", fact.Reason)
	}
	if fact.Decided <= 0 || fact.Total < fact.Decided {
		t.Errorf("expected decided frames within the processed frames, got %+v", fact)
	}
	if fact.Score < 50 {
		t.Errorf("expected the interlaced fixture above a 50 threshold, got %v", fact.Score)
	}
}

// The guard changed with the copy: a run below the confidence share is a failure,
// not a score of zero that looks like a measured zero.
func TestAnalyze_GuardIsAnErrorOnStaticContent(t *testing.T) {
	path := lavfiFixture(t, "color=c=black:s=128x128:d=3", "static.mkv")

	fact, err := (&Detector{}).Analyze(context.Background(), path)
	if !errors.Is(err, ErrLowConfidence) {
		t.Fatalf("expected the confidence guard to be an error, got %v", err)
	}
	if fact.File != "" || fact.Decided != 0 || fact.Total != 0 {
		t.Errorf("expected no fact behind a failed run, got %+v", fact)
	}
	if !strings.Contains(err.Error(), "confidence share") {
		t.Errorf("expected the reason to name the confidence share, got %v", err)
	}
}

// The failure outcomes the port reports as errors.
func TestResult_FailureOutcomes(t *testing.T) {
	cases := []struct {
		name    string
		output  string
		wantErr error
	}{
		{"no report", "frame= 10 stats\nsome output without a report", ErrNoReport},
		{"zero frames", "Multi frame detection: TFF: 0 BFF: 0 Progressive: 0 Undetermined: 0", ErrZeroFrames},
		{"below the confidence share", "Multi frame detection: TFF: 10 BFF: 0 Progressive: 30 Undetermined: 60", ErrLowConfidence},
		{"nothing decided", "Multi frame detection: TFF: 0 BFF: 0 Progressive: 0 Undetermined: 50", ErrLowConfidence},
	}
	for _, tc := range cases {
		fact, err := (&Detector{}).collect(strings.NewReader(tc.output)).result("file.mkv")
		if !errors.Is(err, tc.wantErr) {
			t.Errorf("%s: expected %v, got %v", tc.name, tc.wantErr, err)
		}
		if fact.Score != 0 || fact.Reason != "" {
			t.Errorf("%s: expected no measurement behind the error, got %+v", tc.name, fact)
		}
		if errors.Is(err, ErrLowConfidence) && !strings.Contains(err.Error(), "confidence share") {
			t.Errorf("%s: expected the reason to name the confidence share, got %v", tc.name, err)
		}
	}
}

// A run that decided every frame as progressive is a measurement of zero, which
// must stay apart from a run the guard refused to report.
func TestResult_FullyDecidedProgressiveIsAMeasuredZero(t *testing.T) {
	fact, err := (&Detector{}).collect(strings.NewReader(
		"Multi frame detection: TFF: 0 BFF: 0 Progressive: 40 Undetermined: 0")).result("file.mkv")
	if err != nil {
		t.Fatalf("expected a measurement, got %v", err)
	}
	if fact.Score != 0 || fact.Decided != 40 || fact.Total != 40 {
		t.Errorf("expected a measured zero over 40 decided frames, got %+v", fact)
	}
}

// A run that decided exactly the confidence share is a measurement.
func TestResult_ExactlyTheConfidenceShareIsReported(t *testing.T) {
	fact, err := (&Detector{}).collect(strings.NewReader(
		"Multi frame detection: TFF: 10 BFF: 0 Progressive: 10 Undetermined: 20")).result("file.mkv")
	if err != nil {
		t.Fatalf("expected a measurement at exactly the confidence share, got %v", err)
	}
	if fact.Decided != 20 || fact.Total != 40 || fact.Score != 50 {
		t.Errorf("expected the counts to be carried with the measurement, got %+v", fact)
	}
}

// The measurement counts decided frames only.
func TestResult_ScoreOverDecidedFramesOnly(t *testing.T) {
	fact, err := (&Detector{}).collect(strings.NewReader(
		"Multi frame detection: TFF: 15 BFF: 0 Progressive: 10 Undetermined: 10")).result("file.mkv")
	if err != nil {
		t.Fatalf("result: %v", err)
	}
	if fact.Score != 60 {
		t.Errorf("expected 60 from 15 interlaced of 25 decided, got %v", fact.Score)
	}
}

// An unparseable count is reported as an error naming the field.
func TestResult_UnparseableCountNamesField(t *testing.T) {
	_, err := (&Detector{}).collect(strings.NewReader(
		"Multi frame detection: TFF: N/A BFF: 0 Progressive: 0 Undetermined: 0")).result("file.mkv")
	if err == nil || !strings.Contains(err.Error(), "TFF") {
		t.Errorf("expected the field-named parse error, got %v", err)
	}
}

// Only the multi-frame report line is parsed.
func TestParseReportLine_UsesMultiFrameLineOnly(t *testing.T) {
	single := "Single frame detection: TFF:     1 BFF:     0 Progressive:     0 Undetermined:     0"
	multi := "Multi frame detection: TFF:    10 BFF:     2 Progressive:     3 Undetermined:     4"

	for _, input := range []string{single + "\n" + multi, multi + "\n" + single} {
		for line := range strings.SplitSeq(input, "\n") {
			c, matched, err := parseReportLine(line)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			if !matched {
				continue
			}
			if c.tff != 10 || c.bff != 2 || c.progressive != 3 || c.undetermined != 4 {
				t.Errorf("expected the multi-frame counts, got %+v", c)
			}
		}
	}

	if _, matched, err := parseReportLine(single); err != nil || matched {
		t.Errorf("expected the single-frame line to be ignored, got matched=%v err=%v", matched, err)
	}
}

// CR and LF are both line boundaries, and the last report wins.
func TestCollect_CarriageReturnReportAndLastMatchWins(t *testing.T) {
	out := (&Detector{}).collect(strings.NewReader(
		"frame=    1 stats\r" +
			"Multi frame detection: TFF:     1 BFF:     0 Progressive:     0 Undetermined:     0\r" +
			"frame=    2 stats\n" +
			"Multi frame detection: TFF:    10 BFF:     2 Progressive:     3 Undetermined:     4\n"))

	if !out.sawReport {
		t.Fatal("expected the carriage-return report to be parsed as its own line")
	}
	if out.counts.tff != 10 {
		t.Errorf("expected the last match to win, got %+v", out.counts)
	}
}

// A zero-value Detector uses the defaults.
func TestAnalyze_ZeroValueUsesDefaults(t *testing.T) {
	det := &Detector{}
	if det.FFmpegPath != "" || det.Timeout != 0 || det.Status != nil {
		t.Errorf("expected the zero value to be the defaults, got %+v", det)
	}
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skipf("ffmpeg not installed: %v", err)
	}
	path := lavfiFixture(t, "testsrc2=size=128x128:rate=25:duration=2", "interlaced.mkv")
	fact, err := det.Analyze(context.Background(), path)
	if err != nil {
		t.Fatalf("Analyze failed: %v", err)
	}
	if fact.Reason != "" {
		t.Errorf("expected a measurement, got %q", fact.Reason)
	}
}

// A run failure carries the tool's reason, not only the exit status.
func TestAnalyze_RunFailureCarriesToolMessage(t *testing.T) {
	binary := ffmpegOrSkip(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "audioonly.m4a")
	if err := exec.Command(binary, "-hide_banner", "-loglevel", "error", "-y",
		"-f", "lavfi", "-i", "sine=frequency=440:duration=3", "-c:a", "aac", path).Run(); err != nil {
		t.Skipf("cannot build audio-only fixture: %v", err)
	}

	_, err := (&Detector{}).Analyze(context.Background(), path)
	if err == nil {
		t.Fatal("expected an error for an input with no video stream")
	}
	if strings.TrimSpace(err.Error()) == "exit status 1" {
		t.Errorf("expected the tool's message in the error, got %v", err)
	}
	if !strings.Contains(err.Error(), "stream") {
		t.Errorf("expected the tool's reason for the failure, got %v", err)
	}
}

// A cancelled run reports no measurement.
func TestAnalyze_Cancellation(t *testing.T) {
	binary := ffmpegOrSkip(t)
	path := lavfiFixture(t, "testsrc2=size=128x128:rate=25:duration=2", "interlaced.mkv")

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := (&Detector{FFmpegPath: binary}).Analyze(ctx, path)
	if err == nil {
		t.Fatal("expected an error for a cancelled context")
	}
	if !errors.Is(err, context.Canceled) {
		t.Errorf("expected a cancellation error, got %v", err)
	}
}

// The time limit applies on top of the caller's context.
func TestAnalyze_TimeoutApplies(t *testing.T) {
	binary := ffmpegOrSkip(t)
	path := lavfiFixture(t, "testsrc2=size=128x128:rate=25:duration=5", "interlaced.mkv")

	_, err := (&Detector{FFmpegPath: binary, Timeout: 1 * time.Millisecond}).Analyze(context.Background(), path)
	if err == nil {
		t.Fatal("expected an error when the time limit expires")
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("expected a deadline error, got %v", err)
	}
}

// The path is passed through, and the tool's own message is returned.
func TestAnalyze_RelativePathPassedThrough(t *testing.T) {
	binary := ffmpegOrSkip(t)
	_, err := (&Detector{FFmpegPath: binary}).Analyze(context.Background(), "relative/path.mp4")
	if err == nil {
		t.Fatal("expected the tool to report the path problem")
	}
	if !strings.Contains(err.Error(), "relative/path.mp4") {
		t.Errorf("expected the tool's message to name the path, got %v", err)
	}
	if strings.Contains(err.Error(), "must be absolute") {
		t.Errorf("expected no absolute-path rule in the library, got %v", err)
	}
}

// statusCounts reads the status output as a sequence of frame counts.
func statusCounts(t *testing.T, out string) []int {
	t.Helper()
	lines := strings.Split(strings.TrimRight(out, "\r\n"), "\r")
	counts := make([]int, 0, len(lines))
	for _, line := range lines {
		if !strings.HasSuffix(line, " frames processed") {
			t.Errorf("expected a status line, got %q", line)
			continue
		}
		n, err := strconv.Atoi(strings.TrimSuffix(line, " frames processed"))
		if err != nil {
			t.Errorf("expected a frame count in %q", line)
			continue
		}
		counts = append(counts, n)
	}
	return counts
}

// Status lines reach the caller's writer, CR terminated, and never decrease.
func TestAnalyze_StatusLines(t *testing.T) {
	binary := ffmpegOrSkip(t)
	path := lavfiFixture(t, "testsrc2=size=128x128:rate=25:duration=6", "interlaced.mkv")

	var buf bytes.Buffer
	det := &Detector{FFmpegPath: binary, Status: &buf, Timeout: 30 * time.Second}
	if _, err := det.Analyze(context.Background(), path); err != nil {
		t.Fatalf("Analyze failed: %v", err)
	}

	counts := statusCounts(t, buf.String())
	if len(counts) == 0 {
		t.Fatal("expected status output from a run with a writer")
	}
	last := -1
	for _, n := range counts {
		if n < last {
			t.Errorf("status counts decreased: %d after %d", n, last)
		}
		last = n
	}
}

// Several progress updates need a file long enough for the run to outlast one
// progress interval, so this test runs only when the flag is passed.
func TestAnalyze_LongRunStatusNonDecreasing(t *testing.T) {
	if !*longRun {
		t.Skip("long run skipped: pass -long-run to run it")
	}
	binary := ffmpegOrSkip(t)
	path := lavfiFixture(t, "testsrc2=size=128x128:rate=25:duration=120", "interlaced_long.mkv")

	var buf bytes.Buffer
	if _, err := (&Detector{FFmpegPath: binary, Status: &buf}).Analyze(context.Background(), path); err != nil {
		t.Fatalf("Analyze failed: %v", err)
	}

	counts := statusCounts(t, buf.String())
	if len(counts) < 2 {
		t.Fatalf("expected multiple status lines, got %v", counts)
	}
	last := -1
	for _, n := range counts {
		if n < last {
			t.Errorf("status counts decreased: %d after %d", n, last)
		}
		last = n
	}
}

// Nothing is written when no writer is given.
func TestAnalyze_StatusNothingWithoutWriter(t *testing.T) {
	if strings.Join((&Detector{}).buildArgs("x"), " ") != "-hide_banner -loglevel info -nostats -i x -vf idet=intl_thres=1.04:prog_thres=1.5 -an -f null -" {
		t.Errorf("expected no stats output without a writer, got %v", (&Detector{}).buildArgs("x"))
	}
}

// A failing writer stops status writing without losing the measurement.
func TestStatusFailingWriterKeepsTheMeasurement(t *testing.T) {
	binary := ffmpegOrSkip(t)
	path := lavfiFixture(t, "testsrc2=size=128x128:rate=25:duration=3", "interlaced.mkv")

	w := &failingWriter{}
	fact, err := (&Detector{FFmpegPath: binary, Status: w}).Analyze(context.Background(), path)
	if err != nil {
		t.Fatalf("Analyze failed: %v", err)
	}
	if fact.Score == 0 {
		t.Error("expected a measurement even when the writer fails")
	}
	if w.writes != 1 {
		t.Errorf("expected writing to stop after the first failure, got %d attempts", w.writes)
	}
}

type failingWriter struct {
	writes int
}

func (f *failingWriter) Write([]byte) (int, error) {
	f.writes++
	return 0, errors.New("write failed")
}

// The measurement is read back from the recorded output on disk, and a failure
// names that file so the run can be inspected after it is over.
func TestCollectRecord_ReadsFromDiskAndNamesTheRecord(t *testing.T) {
	dir := t.TempDir()
	name := filepath.Join(dir, "record.log")
	if err := os.WriteFile(name, []byte("frame= 10 stats\nMulti frame detection: TFF: 15 BFF: 0 Progressive: 10 Undetermined: 10\n"), 0o644); err != nil {
		t.Fatalf("write record: %v", err)
	}

	out, err := (&Detector{}).collectRecord(name)
	if err != nil {
		t.Fatalf("collectRecord: %v", err)
	}
	if out.lines == 0 || out.record != name {
		t.Errorf("expected the record to be read from disk and named, got %+v", out)
	}

	_, err = out.result("file.mkv")
	if err != nil {
		t.Fatalf("result: %v", err)
	}

	failed := &runOutput{record: name}
	if !strings.Contains(failed.noteSuffix(), name) {
		t.Errorf("expected the failure to name the record file, got %v", failed.noteSuffix())
	}
}
