// Package features groups normalized records into time bins and derives
// features from the resulting counts.
package features

import (
	"errors"
	"fmt"
	"time"

	"github.com/deluxesande/shoal/internal/event"
)

const (
	binWidth     = time.Second
	maxEmptyBins = 3600
)

// ErrClosedBin means a record belongs to a bin that has already been emitted.
var ErrClosedBin = errors.New("record belongs to a closed bin")

// ErrGapTooLarge means advancing would emit too many empty bins at once.
var ErrGapTooLarge = errors.New("gap between bins is too large")

// Bin holds the counts and traffic totals for one UTC second.
type Bin struct {
	Start        time.Time
	Count        int
	ClientErrors int
	BytesOut     int64
	Packets      int64
}

// HTTPFeatures holds the request rate and, when defined, the fraction of
// requests with a 4xx status.
type HTTPFeatures struct {
	RequestRate      float64
	Error4xxRatio    float64
	HasError4xxRatio bool
}

// HTTPFeatures computes the HTTP metrics for b. An empty bin has a zero
// request rate and HasError4xxRatio is false because there are no requests.
func (b Bin) HTTPFeatures() HTTPFeatures {
	result := HTTPFeatures{
		RequestRate: float64(b.Count) / binWidth.Seconds(),
	}
	if b.Count > 0 {
		result.Error4xxRatio = float64(b.ClientErrors) / float64(b.Count)
		result.HasError4xxRatio = true
	}

	return result
}

// Binner accumulates one stream of records in UTC one-second bins. Its zero
// value is ready to use.
type Binner struct {
	current Bin
	started bool
}

// Push adds a record to its one-second bin. When a record starts a later bin,
// Push emits the previous bin and any empty bins between them. It rejects
// records from an earlier bin and gaps requiring more than 3,600 empty bins.
// Use Flush to retrieve the final bin when no more records will arrive.
func (b *Binner) Push(record event.Event, emit func(Bin) error) error {
	start := record.TS.UTC().Truncate(binWidth)

	if !b.started {
		b.current = Bin{Start: start}
		b.started = true
	} else {
		if start.Before(b.current.Start) {
			return fmt.Errorf("%w: record %v is before current bin %v", ErrClosedBin, record.TS, b.current.Start)
		}
		if err := b.Advance(start, emit); err != nil {
			return err
		}
	}

	b.current.Count++
	b.current.BytesOut += record.BytesOut
	b.current.Packets += record.Packets
	if record.Status >= 400 && record.Status < 500 {
		b.current.ClientErrors++
	}

	return nil
}

// Advance emits bins whose end time is at or before cutoff, including empty
// bins. It does nothing before the first record. A single call can close at
// most maxEmptyBins+1 bins.
func (b *Binner) Advance(cutoff time.Time, emit func(Bin) error) error {
	if !b.started {
		return nil
	}

	end := cutoff.UTC().Truncate(binWidth)
	if end.Sub(b.current.Start) > (maxEmptyBins+1)*binWidth {
		return fmt.Errorf("%w: cannot advance more than %d bins at once", ErrGapTooLarge, maxEmptyBins+1)
	}

	for b.current.Start.Before(end) {
		if err := emit(b.current); err != nil {
			return err
		}
		b.current = Bin{Start: b.current.Start.Add(binWidth)}
	}

	return nil
}

// Flush returns and clears the current bin. It reports false if there are
// no pending records.
func (b *Binner) Flush() (Bin, bool) {
	if b.current.Count == 0 {
		return Bin{}, false
	}

	closed := b.current
	b.current = Bin{}
	b.started = false
	return closed, true
}

// Reset discards the open bin. The next record starts a new one.
func (b *Binner) Reset() {
	*b = Binner{}
}
