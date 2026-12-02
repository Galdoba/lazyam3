// Package idet measures how much of a media file ffmpeg's idet filter
// classifies as interlaced, and implements the domain analysis port.
//
// A run decodes the media through the idet filter and reports the measurement:
// the share of the frames the filter could decide that it classified as
// interlaced. Frames the filter could not decide are not in the denominator,
// because a frame whose two fields are nearly identical renders the same whether
// it is deinterlaced or not, so for the caller's decision it behaves like
// progressive content.
//
// A run that produced no measurement is an error, so the presence of an error is
// the marker that no measurement exists. That covers a run with less than
// ConfidenceShare of its processed frames decided, which has no trustworthy
// evidence, and is kept apart from a run that measured zero: the first reports a
// failure, the second reports a measurement of zero. A run that decoded no
// frames, or produced no report, is an error too.
//
// Comparing the measurement against a threshold belongs to the caller: the
// package reports a measurement, not a decision.
package idet

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/Galdoba/lazyam3/internal/domain/ingest"
)

// Fixed parameters. The classifier thresholds and the confidence share define
// what the reported number means, so they are constants rather than settings a
// caller can change: the same file would score differently per caller while the
// caller compares against one threshold.
const (
	DefaultTimeout       = 5 * time.Minute
	InterlaceThreshold   = 1.04
	ProgressiveThreshold = 1.5
	ConfidenceShare      = 0.5
)

// maxNotes bounds the tool output kept for a failure message. Progress lines are
// written as status and not kept, so this holds report and diagnostic lines only.
const maxNotes = 4096

// Sentinels for the outcomes that produced no measurement.
var (
	ErrNoReport      = errors.New("could not find idet report in ffmpeg output")
	ErrZeroFrames    = errors.New("ffmpeg reported zero frames")
	ErrLowConfidence = fmt.Errorf("run decided fewer frames than the confidence share %v", ConfidenceShare)
)

// The implementation must satisfy the domain port it serves.
var _ ingest.Analyzer = (*Detector)(nil)

// Detector configures a measurement run. Its zero value uses the defaults: ffmpeg
// from PATH, DefaultTimeout, and no status output.
type Detector struct {
	FFmpegPath string
	Timeout    time.Duration
	// Status receives one status line per progress update, "N frames processed",
	// terminated by '\r'. Nil writes nothing. A writer that fails stops further
	// status lines without affecting the returned measurement.
	Status io.Writer
}

// Analyze runs the idet filter on path and returns the fact for it.
func (d *Detector) Analyze(ctx context.Context, path string) (ingest.Interlace, error) {
	ffmpeg, err := d.resolveFFmpeg()
	if err != nil {
		return ingest.Interlace{}, err
	}

	// The configured time limit applies on top of the caller's context.
	if d.Timeout != 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, d.Timeout)
		defer cancel()
	}

	record, err := os.CreateTemp("", "idet-*.log")
	if err != nil {
		return ingest.Interlace{}, fmt.Errorf("open scan record: %w", err)
	}
	fmt.Println("idet: record file:", record.Name())

	// One writer for everything the tool writes, so a report cannot land on a
	// stream the caller never reads.
	cmd := exec.CommandContext(ctx, ffmpeg, d.buildArgs(path)...)
	cmd.Stdout = record
	cmd.Stderr = record

	runErr := cmd.Run()
	if cerr := record.Close(); cerr != nil {
		return ingest.Interlace{}, fmt.Errorf("close scan record %s: %w", record.Name(), cerr)
	}

	out, err := d.collectRecord(record.Name())
	if err != nil {
		return ingest.Interlace{}, err
	}

	if runErr != nil {
		if ctx.Err() != nil {
			return ingest.Interlace{}, fmt.Errorf("ffmpeg cancelled: %w", ctx.Err())
		}
		return ingest.Interlace{}, fmt.Errorf("ffmpeg: %w%s", runErr, out.noteSuffix())
	}
	if out.scanErr != nil && !errors.Is(out.scanErr, io.EOF) {
		return ingest.Interlace{}, fmt.Errorf("read ffmpeg output: %w", out.scanErr)
	}

	return out.result(path)
}

// collectRecord reads the recorded output back from disk, which is the source
// the measurement is built from.
func (d *Detector) collectRecord(name string) (*runOutput, error) {
	f, err := os.Open(name)
	if err != nil {
		return nil, fmt.Errorf("read scan record: %w", err)
	}
	defer func() { _ = f.Close() }()

	out := d.collect(f)
	out.record = name
	fmt.Printf("idet: read %d lines, report=%v counts=%v\n", out.lines, out.sawReport, out.counts)
	if out.scanErr != nil {
		fmt.Println("idet: scan error:", out.scanErr)
	}
	return out, nil
}

// collect reads ffmpeg output on the caller's own call: progress lines become
// status, report lines are parsed, anything else is kept for the failure
// message. No queue, so no update can be dropped.
func (d *Detector) collect(r io.Reader) *runOutput {
	out := &runOutput{}
	status := d.Status
	scanner := bufio.NewScanner(r)
	scanner.Split(splitCRLF)

	for scanner.Scan() {
		line := scanner.Text()
		out.lines++
		fmt.Printf("idet: line %d: %q\n", out.lines, line)

		if c, matched, err := parseReportLine(line); matched {
			if err != nil {
				// Keep reading so the child process finishes before the error is
				// returned; the run error keeps precedence over this one.
				if out.parseErr == nil {
					out.parseErr = err
				}
			} else {
				out.counts = c
				out.sawReport = true
			}
			continue
		}

		if m := statusRe.FindStringSubmatch(line); m != nil {
			if status != nil {
				if frame, err := strconv.Atoi(m[1]); err == nil {
					if _, werr := fmt.Fprintf(status, "%d frames processed\r", frame); werr != nil {
						// The caller's writer is failing. Stop writing and let the run
						// finish and return the measurement.
						status = nil
					}
				}
			}
			continue
		}

		if out.notes.Len() < maxNotes {
			out.notes.WriteString(line)
			out.notes.WriteString("\n")
		}
	}

	out.scanErr = scanner.Err()
	return out
}

// runOutput is what one pass over ffmpeg output produced.
type runOutput struct {
	record    string
	lines     int
	counts    counts
	sawReport bool
	parseErr  error
	scanErr   error
	notes     bytes.Buffer
}

// result turns collected output into the fact, or the error explaining why no
// measurement exists.
func (o *runOutput) result(path string) (ingest.Interlace, error) {
	if o.parseErr != nil {
		return ingest.Interlace{}, o.parseErr
	}
	if !o.sawReport {
		return ingest.Interlace{}, fmt.Errorf("%w%s", ErrNoReport, o.noteSuffix())
	}
	if o.counts.total() == 0 {
		return ingest.Interlace{}, ErrZeroFrames
	}
	if !o.counts.confident() {
		return ingest.Interlace{}, fmt.Errorf("%w (%d of %d frames decided)", ErrLowConfidence, o.counts.decided(), o.counts.total())
	}
	return ingest.Interlace{
		File:    path,
		Score:   o.counts.score(),
		Decided: o.counts.decided(),
		Total:   o.counts.total(),
	}, nil
}

// noteSuffix appends the tool output behind a failure so the error reports the
// reason, not only the exit status.
func (o *runOutput) noteSuffix() string {
	msg := strings.TrimSpace(o.notes.String())
	if msg == "" {
		return fmt.Sprintf("\nnothing recorded in %s", o.record)
	}
	return fmt.Sprintf("\nffmpeg output recorded in %s:\n%s", o.record, msg)
}

// counts holds one idet report line.
type counts struct {
	tff          int
	bff          int
	progressive  int
	undetermined int
}

func (c counts) interlaced() int { return c.tff + c.bff }
func (c counts) decided() int    { return c.interlaced() + c.progressive }
func (c counts) total() int      { return c.decided() + c.undetermined }

// confident reports whether enough of the processed frames were decided for the
// number to mean anything.
func (c counts) confident() bool {
	if c.decided() == 0 {
		return false
	}
	return float64(c.decided()) >= ConfidenceShare*float64(c.total())
}

// score is the percentage of decided frames classified as interlaced. Undecided
// frames are outside the denominator.
func (c counts) score() float64 {
	if c.decided() == 0 {
		return 0
	}
	return float64(c.interlaced()) / float64(c.decided()) * 100
}

var (
	reportRe   = regexp.MustCompile(`Multi frame detection: TFF:\s*(\S+)\s+BFF:\s*(\S+)\s+Progressive:\s*(\S+)\s+Undetermined:\s*(\S+)`)
	statusRe   = regexp.MustCompile(`frame=\s*(\d+)`)
	idetFields = []string{"TFF", "BFF", "Progressive", "Undetermined"}
)

// parseReportLine reads one idet report line. A non-numeric count is reported as
// an error naming the field, which is why the pattern accepts any token rather
// than digits only.
func parseReportLine(line string) (counts, bool, error) {
	m := reportRe.FindStringSubmatch(line)
	if m == nil {
		return counts{}, false, nil
	}

	var c counts
	for i, field := range idetFields {
		v, err := strconv.Atoi(m[i+1])
		if err != nil {
			return counts{}, true, fmt.Errorf("parse %s count %q: %w", field, m[i+1], err)
		}
		switch i {
		case 0:
			c.tff = v
		case 1:
			c.bff = v
		case 2:
			c.progressive = v
		case 3:
			c.undetermined = v
		}
	}
	return c, true, nil
}

// resolveFFmpeg returns the ffmpeg binary to use.
func (d *Detector) resolveFFmpeg() (string, error) {
	if d.FFmpegPath != "" {
		return d.FFmpegPath, nil
	}
	p, err := exec.LookPath("ffmpeg")
	if err != nil {
		return "", fmt.Errorf("ffmpeg not found: %w", err)
	}
	return p, nil
}

// buildArgs assembles the ffmpeg command line. The log level is pinned so an
// environment wrapper cannot suppress the report, and progress lines need the
// stats output, so -nostats is only used when no status writer is registered.
func (d *Detector) buildArgs(path string) []string {
	args := []string{"-hide_banner", "-loglevel", "info"}
	if d.Status == nil {
		args = append(args, "-nostats")
	}
	return append(args, "-i", path, "-vf", d.filterString(), "-an", "-f", "null", "-")
}

// filterString builds the idet filter argument. Full precision is kept because
// rounding to two digits would change the value ffmpeg parses.
func (d *Detector) filterString() string {
	return fmt.Sprintf("idet=intl_thres=%s:prog_thres=%s",
		strconv.FormatFloat(InterlaceThreshold, 'f', -1, 64),
		strconv.FormatFloat(ProgressiveThreshold, 'f', -1, 64))
}

// splitCRLF is a bufio.SplitFunc that treats both '\r' and '\n' as line
// boundaries, matching how ffmpeg writes progress lines to a non-tty stderr.
func splitCRLF(data []byte, atEOF bool) (advance int, token []byte, err error) {
	if atEOF && len(data) == 0 {
		return 0, nil, nil
	}
	if i := bytes.IndexAny(data, "\r\n"); i >= 0 {
		return i + 1, data[:i], nil
	}
	if atEOF {
		return len(data), data, nil
	}
	return 0, nil, nil
}
