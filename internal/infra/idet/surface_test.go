package idet

import (
	"reflect"
	"testing"

	"github.com/Galdoba/lazyam3/internal/domain/ingest"
)

// Requirement: the implementation serves the domain port, a path in and a
// measurement out, with an error for a run that produced no measurement.
func TestPublicSurfaceIsTheAnalysisPort(t *testing.T) {
	detType := reflect.TypeOf(&Detector{})
	if detType.NumMethod() != 1 {
		t.Errorf("expected one method on Detector, got %d", detType.NumMethod())
	}
	method, ok := detType.MethodByName("Analyze")
	if !ok {
		t.Fatal("expected Detector.Analyze")
	}
	if method.Type.NumIn() != 3 || method.Type.NumOut() != 2 {
		t.Fatalf("expected Analyze(ctx, path) (ingest.Interlace, error), got %v", method.Type)
	}
	if method.Type.In(1).String() != "context.Context" || method.Type.In(2).Kind() != reflect.String {
		t.Errorf("expected a context and a path, got %v", method.Type)
	}
	if method.Type.Out(0).String() != "ingest.Interlace" || method.Type.Out(1).String() != "error" {
		t.Errorf("expected (ingest.Interlace, error), got %v", method.Type)
	}

	var _ ingest.Analyzer = (*Detector)(nil)
}

// Requirement: settings that do not change the meaning of the measurement, and no
// others.
func TestSettingsCannotChangeTheMeasurementMeaning(t *testing.T) {
	fields := make([]string, 0, 3)
	for i := 0; i < reflect.TypeOf(Detector{}).NumField(); i++ {
		fields = append(fields, reflect.TypeOf(Detector{}).Field(i).Name)
	}
	if len(fields) != 3 || fields[0] != "FFmpegPath" || fields[1] != "Timeout" || fields[2] != "Status" {
		t.Errorf("expected exactly the binary path, the time limit, and the status writer, got %v", fields)
	}
}
