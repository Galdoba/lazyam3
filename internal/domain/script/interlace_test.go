package script

import (
	"testing"

	"github.com/Galdoba/lazyam3/internal/domain/ingest"
)

func TestShouldDeinterlace(t *testing.T) {
	tests := []struct {
		name      string
		fact      ingest.Interlace
		threshold float64
		want      bool
	}{
		{
			name:      "above the threshold",
			fact:      ingest.Interlace{File: "12254.mkv", Score: 60, Decided: 60, Total: 100},
			threshold: 50,
			want:      true,
		},
		{
			name:      "exactly the threshold",
			fact:      ingest.Interlace{File: "12254.mkv", Score: 50, Decided: 50, Total: 100},
			threshold: 50,
			want:      true,
		},
		{
			name:      "below the threshold",
			fact:      ingest.Interlace{File: "12254.mkv", Score: 49.9, Decided: 40, Total: 100},
			threshold: 50,
			want:      false,
		},
		{
			name:      "measured as zero",
			fact:      ingest.Interlace{File: "12254.mkv", Score: 0, Decided: 100, Total: 100},
			threshold: 0,
			want:      true,
		},
		{
			name:      "unmeasured fact decides no filter",
			fact:      ingest.Interlace{File: "12254.mkv", Reason: "no report produced"},
			threshold: 0,
			want:      false,
		},
	}

	for _, tt := range tests {
		if got := ShouldDeinterlace(tt.fact, tt.threshold); got != tt.want {
			t.Errorf("%s: ShouldDeinterlace = %v, want %v", tt.name, got, tt.want)
		}
	}
}
