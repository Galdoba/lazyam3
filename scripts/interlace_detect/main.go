package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// The idet filter prints a final report to stderr when the filter graph is
// torn down. The two lines we care about look like:
//
//	Single frame detection: TFF:    10 BFF:     0 Progressive:     0 Undetermined:     0
//	Multi frame detection: TFF:    10 BFF:     0 Progressive:     0 Undetermined:     0
//
// A frame is interlaced when it is classified as top-field-first (TFF) or
// bottom-field-first (BFF).
var (
	singleRe = regexp.MustCompile(`Single frame detection: TFF:\s*(\d+)\s+BFF:\s*(\d+)\s+Progressive:\s*(\d+)\s+Undetermined:\s*(\d+)`)
	multiRe  = regexp.MustCompile(`Multi frame detection: TFF:\s*(\d+)\s+BFF:\s*(\d+)\s+Progressive:\s*(\d+)\s+Undetermined:\s*(\d+)`)
)

type idetStats struct {
	tff          int
	bff          int
	progressive  int
	undetermined int
}

func (s idetStats) interlaced() int { return s.tff + s.bff }
func (s idetStats) total() int      { return s.tff + s.bff + s.progressive + s.undetermined }

func parseStats(out string, re *regexp.Regexp) (idetStats, bool) {
	m := re.FindStringSubmatch(out)
	if m == nil {
		return idetStats{}, false
	}
	var s idetStats
	s.tff, _ = strconv.Atoi(m[1])
	s.bff, _ = strconv.Atoi(m[2])
	s.progressive, _ = strconv.Atoi(m[3])
	s.undetermined, _ = strconv.Atoi(m[4])
	return s, true
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: interlace_detect <absolute-path-to-media-file> [-multi]")
		os.Exit(2)
	}
	path := os.Args[1]

	if !filepath.IsAbs(path) {
		fmt.Fprintf(os.Stderr, "error: path must be absolute, got %q\n", path)
		os.Exit(2)
	}

	if _, err := os.Stat(path); err != nil {
		fmt.Fprintf(os.Stderr, "error: cannot access %s: %v\n", path, err)
		os.Exit(1)
	}

	useMulti := false
	for _, a := range os.Args[2:] {
		if a == "-multi" {
			useMulti = true
		}
	}

	re := singleRe
	if useMulti {
		re = multiRe
	}

	cmd := exec.Command("ffmpeg", "-hide_banner", "-nostats", "-i", path, "-vf", "idet", "-an", "-f", "null", "-")
	var stderr strings.Builder
	cmd.Stdout = io.Discard
	cmd.Stderr = &stderr

	runErr := cmd.Run()

	stats, ok := parseStats(stderr.String(), re)
	if !ok {
		fmt.Fprintln(os.Stderr, "error: could not find idet report in ffmpeg output")
		if runErr != nil {
			fmt.Fprintf(os.Stderr, "ffmpeg: %v\n", runErr)
		}
		fmt.Fprintln(os.Stderr, "--- ffmpeg stderr ---")
		fmt.Fprintln(os.Stderr, stderr.String())
		os.Exit(1)
	}

	total := stats.total()
	if total == 0 {
		fmt.Fprintln(os.Stderr, "error: ffmpeg reported zero frames")
		os.Exit(1)
	}

	pct := float64(stats.interlaced()) / float64(total) * 100
	fmt.Printf("%.2f\n", pct)
}
