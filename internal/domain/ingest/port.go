package ingest

import "context"

// Organizer defines the contract for organizing files into MediaUnits.
// Infrastructure implements this interface; domain only depends on the interface.
type Organizer interface {
	// Ingest scans a directory, groups files by product ID, probes streams,
	// measures the unit's media file, and returns MediaUnit. Infrastructure
	// handles the actual IO.
	Ingest(ctx context.Context, dir string) (MediaUnit, error)
}

// Analyzer measures how much of a media file is interlaced. Infrastructure
// implements this interface; domain only depends on the interface.
type Analyzer interface {
	// Analyze runs one measurement pass over path and returns the fact for it.
	// A returned error means the run produced no measurement, which the fact
	// carries as its reason.
	Analyze(ctx context.Context, path string) (Interlace, error)
}
