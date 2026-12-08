package features

import (
	"fmt"
	"time"
)

type Bin struct {
	Start time.Time
	Count int
}

type Binner struct {
	current Bin
}

func (b *Binner) Push(ts time.Time) (Bin, bool, error) {
	start := ts.UTC().Truncate(time.Second)

	if b.current.Count == 0 {
		b.current = Bin{Start: start, Count: 1}
		return Bin{}, false, nil
	}

	if start.Before(b.current.Start) {
		return Bin{}, false, fmt.Errorf("request belongs to an earlier replay window")
	}

	if start.Equal(b.current.Start) {
		b.current.Count++
		return Bin{}, false, nil
	}

	closed := b.current
	b.current = Bin{Start: start, Count: 1}
	return closed, true, nil
}

func (b *Binner) Flush() (Bin, bool) {
	if b.current.Count == 0 {
		return Bin{}, false
	}

	closed := b.current
	b.current = Bin{}
	return closed, true
}
