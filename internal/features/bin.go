package features

import (
	"fmt"
	"time"

	"github.com/deluxesande/shoal/internal/event"
)

type Bin struct {
	Start        time.Time
	Count        int
	ClientErrors int
}

type HTTPFeatures struct {
	RequestRate   float64
	Error4xxRatio float64
}

func (b Bin) HTTPFeatures() HTTPFeatures {
	return HTTPFeatures{
		RequestRate:   float64(b.Count),
		Error4xxRatio: float64(b.ClientErrors) / float64(b.Count),
	}
}

type Binner struct {
	current Bin
}

func (b *Binner) Push(record event.Event) (Bin, bool, error) {
	start := record.TS.UTC().Truncate(time.Second)

	if b.current.Count > 0 && start.Before(b.current.Start) {
		return Bin{}, false, fmt.Errorf("request belongs to an earlier replay window")
	}

	var closed Bin
	if b.current.Count == 0 || !start.Equal(b.current.Start) {
		closed = b.current
		b.current = Bin{Start: start}
	}

	// Count the incoming request in its own window
	b.current.Count++
	if record.Status >= 400 && record.Status < 500 {
		b.current.ClientErrors++
	}

	return closed, closed.Count > 0, nil
}

func (b *Binner) Flush() (Bin, bool) {
	if b.current.Count == 0 {
		return Bin{}, false
	}

	closed := b.current
	b.current = Bin{}
	return closed, true
}
