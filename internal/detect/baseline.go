package detect

import (
	"math"
	"time"
)

const baselineAlpha = 0.01

type Score struct {
	Z        float64
	HasScore bool
	Ready    bool
}

type Baseline struct {
	initialized bool
	startedAt   time.Time
	warmup      time.Duration
	mean        float64
	variance    float64
}

func NewBaseline(warmup time.Duration) *Baseline {
	return &Baseline{warmup: warmup}
}

// Observe scores a value against the prior baseline, then updates it.
// The first value initializes the baseline and has no score.
func (b *Baseline) Observe(at time.Time, value float64) Score {
	if !b.initialized {
		b.mean = value
		b.startedAt = at
		b.initialized = true
		return Score{}
	}

	// Score first. The floor keeps steady traffic from causing division by zero.
	delta := value - b.mean
	sigma := max(math.Sqrt(b.variance), 0.01*math.Abs(b.mean), 1e-9)
	z := min(12.0, max(-12.0, delta/sigma))

	// Update the baseline.
	b.mean += baselineAlpha * delta
	b.variance = (1 - baselineAlpha) * (b.variance + baselineAlpha*delta*delta)

	return Score{
		Z:        z,
		HasScore: true,
		Ready:    at.Sub(b.startedAt) >= b.warmup,
	}
}
