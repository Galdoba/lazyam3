package ingest

// Interlace is the measured fact about the media file a unit is built from: the
// share of the frames the classifier could decide that it classified as
// interlaced.
//
// The fact carries no flag for whether a measurement exists. A measurement is
// there when Reason is empty; a non-empty Reason is the absence of one and
// names why the run produced no measurement.
type Interlace struct {
	File    string  // file the pass measured
	Score   float64 // percent of decided frames classified as interlaced
	Decided int     // frames the classifier decided
	Total   int     // frames the pass processed
	Reason  string  // why no measurement exists
}
