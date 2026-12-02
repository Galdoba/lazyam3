package script

import (
	"github.com/Galdoba/lazyam3/internal/domain/ingest"
)

// ShouldDeinterlace decides the filter from a measured fact against the
// configured threshold. The comparison is inclusive, so a measurement equal to
// the threshold fires. A fact with no measurement behind it decides no filter.
func ShouldDeinterlace(f ingest.Interlace, threshold float64) bool {
	if f.Reason != "" {
		return false
	}
	return f.Score >= threshold
}
