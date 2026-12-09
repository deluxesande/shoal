package features

import (
	"fmt"
	"time"

	"github.com/deluxesande/shoal/internal/event"
)

const (
	binWidth     = time.Second
	maxEmptyBins = 3600
)

type Bin struct {
	Start        time.Time
	Count        int
	ClientErrors int
	BytesOut     int64
	Packets      int64
}

type HTTPFeatures struct {
	RequestRate      float64
	Error4xxRatio    float64
	HasError4xxRatio bool
}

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

type Binner struct {
	current Bin
}

func (b *Binner) Push(record event.Event, emit func(Bin) error) error {
	start := record.TS.UTC().Truncate(binWidth)
	if b.current.Count > 0 && start.Before(b.current.Start) {
		return fmt.Errorf("request belongs to an earlier replay window")
	}

	if b.current.Count == 0 {
		b.current = Bin{Start: start}
	} else if start.After(b.current.Start) {
		// Emit the current bin and any empty bins in between.
		if start.Sub(b.current.Start) > (maxEmptyBins+1)*binWidth {
			return fmt.Errorf("replay gap exceeds %d empty bins", maxEmptyBins)
		}

		if err := emit(b.current); err != nil {
			return err
		}

		for next := b.current.Start.Add(binWidth); next.Before(start); next = next.Add(binWidth) {
			if err := emit(Bin{Start: next}); err != nil {
				return err
			}
		}

		b.current = Bin{Start: start}
	}

	b.current.Count++
	b.current.BytesOut += record.BytesOut
	b.current.Packets += record.Packets
	if record.Status >= 400 && record.Status < 500 {
		b.current.ClientErrors++
	}

	return nil
}

func (b *Binner) Flush() (Bin, bool) {
	if b.current.Count == 0 {
		return Bin{}, false
	}

	closed := b.current
	b.current = Bin{}
	return closed, true
}
