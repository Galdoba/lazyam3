package pipeline

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Galdoba/lazyam3/internal/domain/ingest"
	"github.com/Galdoba/lazyam3/internal/domain/metadata"
	"github.com/Galdoba/lazyam3/internal/infra/persistence/jsonstore"
	"github.com/Galdoba/lazyam3/internal/platform"
)

const deinterlaceFilter = "yadif,"

// buildUnitWithFact runs one pass for a unit carrying fact and returns the scan
// root, the destination, the script name, and the payload written at build.
func buildUnitWithFact(t *testing.T, fact ingest.Interlace, threshold float64) (string, string, string, map[string]any) {
	t.Helper()
	root, unitDir := sourceRoot(t)
	unit := testUnit()
	unit.Interlace = fact
	for _, name := range unit.Filenames {
		if err := os.WriteFile(filepath.Join(unitDir, name), []byte("test"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	events := make(chan PipelineEvent, 100)
	rd := &fakeRenderer{}
	p := newTestPipeline(t, root,
		&fakeOrganizer{units: map[string]ingest.MediaUnit{unitDir: unit}},
		&fakeRepo{products: map[int64]*metadata.Product{12094: testProduct()}},
		rd, events, false)
	p.interlaceThreshold = threshold

	if _, err := p.RunOnce(context.Background()); err != nil {
		t.Fatalf("RunOnce() error: %v", err)
	}
	if len(rd.scripts) == 0 {
		t.Fatal("no script was built")
	}
	scriptName := filepath.Base(rd.scripts[0].Destination)
	scriptName = strings.TrimSuffix(scriptName, filepath.Ext(scriptName))
	metaDir := filepath.Join(p.destination, "metadata")

	return root, p.destination, scriptName, readProcessingArtifact(t, metaDir, scriptName)
}

// consumeFactRecord writes the completion signal the executor would leave for a
// built script, runs a pass that consumes it, and returns the committed record.
func consumeFactRecord(t *testing.T, root, dest, scriptName string, payload map[string]any) map[string]any {
	t.Helper()
	storePath := filepath.Join(t.TempDir(), "storage.json")
	store, err := jsonstore.New(storePath, nil)
	if err != nil {
		t.Fatalf("jsonstore.New: %v", err)
	}
	defer store.Close()

	data, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}
	donePath := filepath.Join(dest, "metadata", scriptName+".done")
	if err := os.WriteFile(donePath, data, 0o644); err != nil {
		t.Fatal(err)
	}

	p := newTestPipeline(t, root,
		&fakeOrganizer{units: map[string]ingest.MediaUnit{}},
		&fakeRepo{products: map[int64]*metadata.Product{}},
		&fakeRenderer{}, make(chan PipelineEvent, 100), false)
	p.destination = dest
	p.pathBuilder = platform.NewPathBuilder(dest)
	p.store = store

	if _, err := p.RunOnce(context.Background()); err != nil {
		t.Fatalf("RunOnce() error: %v", err)
	}

	raw, err := os.ReadFile(storePath)
	if err != nil {
		t.Fatalf("read store: %v", err)
	}
	for _, line := range strings.Split(string(raw), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		record := map[string]any{}
		if err := json.Unmarshal([]byte(line), &record); err != nil {
			t.Fatalf("parse jsonl line: %v", err)
		}
		if record["script_name"] == scriptName {
			return record
		}
	}
	t.Fatalf("no record committed for script %q", scriptName)
	return nil
}

func TestProcessUnit_UnmeasuredFactStillCountsTheUnitAsProcessed(t *testing.T) {
	root, unitDir := sourceRoot(t)
	unit := testUnit()
	unit.Interlace = ingest.Interlace{Reason: "run decided fewer frames than the confidence share"}
	for _, name := range unit.Filenames {
		if err := os.WriteFile(filepath.Join(unitDir, name), []byte("test"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	events := make(chan PipelineEvent, 100)
	rd := &fakeRenderer{}
	p := newTestPipeline(t, root,
		&fakeOrganizer{units: map[string]ingest.MediaUnit{unitDir: unit}},
		&fakeRepo{products: map[int64]*metadata.Product{12094: testProduct()}},
		rd, events, false)
	p.interlaceThreshold = 50

	out, err := p.RunOnce(context.Background())
	if err != nil {
		t.Fatalf("RunOnce() error: %v", err)
	}
	if out.Processed != 1 || out.Failed != 0 {
		t.Errorf("RunOnce() = %+v, want Processed=1 Failed=0", out)
	}
	if len(rd.scripts) == 0 {
		t.Fatal("no script was built")
	}
	if strings.Contains(rd.scripts[0].Content, deinterlaceFilter) {
		t.Error("a fact with no measurement behind it must not add the filter")
	}
}

func TestProcessUnit_DecisionFollowsTheConfiguredThreshold(t *testing.T) {
	cases := []struct {
		name      string
		score     float64
		threshold float64
		want      bool
	}{
		{"above the threshold", 60, 50, true},
		{"exactly the threshold", 50, 50, true},
		{"below the threshold", 49, 50, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, _, _, payload := buildUnitWithFact(t, ingest.Interlace{
				Score:   tc.score,
				Decided: 60,
				Total:   100,
			}, tc.threshold)
			applied, ok := payload["deinterlace_applied"].(bool)
			if !ok {
				t.Fatalf("deinterlace_applied missing or not a bool: %v", payload["deinterlace_applied"])
			}
			if applied != tc.want {
				t.Errorf("decision for score %v against threshold %v = %v, want %v", tc.score, tc.threshold, applied, tc.want)
			}
		})
	}
}

func TestProcessUnitPayloadCarriesTheFact(t *testing.T) {
	_, _, _, payload := buildUnitWithFact(t, ingest.Interlace{
		File:    "/source/ep1/12094.mp4",
		Score:   60,
		Decided: 60,
		Total:   110,
	}, 50)

	if got := payload["interlace_file"]; got != "/source/ep1/12094.mp4" {
		t.Errorf("interlace_file = %v, want the measured file", got)
	}
	if got := payload["interlace_score"]; got != 60.0 {
		t.Errorf("interlace_score = %v, want 60", got)
	}
	if got := payload["interlace_decided"]; got != float64(60) {
		t.Errorf("interlace_decided = %v, want 60", got)
	}
	if got := payload["interlace_total"]; got != float64(110) {
		t.Errorf("interlace_total = %v, want 110", got)
	}
	if got := payload["deinterlace_applied"]; got != true {
		t.Errorf("deinterlace_applied = %v, want true", got)
	}
}

func TestProcessUnitPayloadRecordsAnUnmeasuredFileWithItsReason(t *testing.T) {
	reason := "the run produced no report"
	_, _, _, payload := buildUnitWithFact(t, ingest.Interlace{
		File:   "/source/ep1/12094.mp4",
		Reason: reason,
	}, 50)

	if payload["interlace_score"] != 0.0 {
		t.Errorf("interlace_score = %v, want 0 for an unmeasured file", payload["interlace_score"])
	}
	if payload["interlace_reason"] != reason {
		t.Errorf("interlace_reason = %v, want %q", payload["interlace_reason"], reason)
	}
	if payload["deinterlace_applied"] == true {
		t.Error("a fact with no measurement behind it must not report the filter as applied")
	}
}

func TestConsumedRecordCarriesTheFactForAMeasuredRender(t *testing.T) {
	root, dest, scriptName, payload := buildUnitWithFact(t, ingest.Interlace{
		File:    "/source/ep1/12094.mp4",
		Score:   70,
		Decided: 60,
		Total:   100,
	}, 50)

	record := consumeFactRecord(t, root, dest, scriptName, payload)
	if record["interlace_file"] != "/source/ep1/12094.mp4" {
		t.Errorf("record file = %v, want the measured file", record["interlace_file"])
	}
	if record["interlace_score"] != 70.0 {
		t.Errorf("record score = %v, want 70", record["interlace_score"])
	}
	if record["interlace_decided"] != float64(60) || record["interlace_total"] != float64(100) {
		t.Errorf("record counts = %v/%v, want 60/100", record["interlace_decided"], record["interlace_total"])
	}
	if record["deinterlace_applied"] != true {
		t.Errorf("record decision = %v, want true", record["deinterlace_applied"])
	}
}

func TestConsumedRecordTellsAnUnmeasuredRenderApartFromAMeasuredZero(t *testing.T) {
	reason := "fewer frames decided than the confidence share"
	root, dest, scriptName, payload := buildUnitWithFact(t, ingest.Interlace{
		File:   "/source/ep1/12094.mp4",
		Reason: reason,
	}, 50)

	record := consumeFactRecord(t, root, dest, scriptName, payload)
	if record["interlace_reason"] != reason {
		t.Errorf("record reason = %v, want %q", record["interlace_reason"], reason)
	}
	if record["deinterlace_applied"] == true {
		t.Error("record must not report the filter as applied for an unmeasured render")
	}
}

func TestConsumedRecordSurvivesARestartBetweenBuildAndConsumption(t *testing.T) {
	root, dest, scriptName, payload := buildUnitWithFact(t, ingest.Interlace{
		File:    "/source/ep1/12094.mp4",
		Score:   80,
		Decided: 40,
		Total:   50,
	}, 50)

	record := consumeFactRecord(t, root, dest, scriptName, payload)
	if record["interlace_score"] != 80.0 {
		t.Errorf("record score after restart = %v, want 80", record["interlace_score"])
	}
	if record["interlace_file"] != "/source/ep1/12094.mp4" {
		t.Errorf("record file after restart = %v", record["interlace_file"])
	}
	if record["deinterlace_applied"] != true {
		t.Errorf("record decision after restart = %v, want true", record["deinterlace_applied"])
	}
}
