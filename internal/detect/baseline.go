// Package detect scores traffic against a rolling baseline and decides which
// request-rate deviations qualify as anomalies.
package detect

import (
	"math"
	"time"
)

const baselineAlpha = 0.01

// Score describes how far a value is above or below the prior baseline.
// HasScore reports whether Z is available; Ready reports whether warmup has ended.
type Score struct {
	Z        float64
	HasScore bool
	Ready    bool
}

// Baseline tracks the moving mean and variance of one metric stream.
type Baseline struct {
	initialized bool
	startedAt   time.Time
	warmup      time.Duration
	mean        float64
	variance    float64
}

// NewBaseline creates a baseline whose warmup is measured from the timestamp
// of its first observation, not the wall clock.
func NewBaseline(warmup time.Duration) *Baseline {
	return &Baseline{warmup: warmup}
}

// Observe scores a value against the prior baseline, then updates it.
// The first value initializes the baseline and has no score. Later values
// can be scored during warmup, but are not ready to trigger anomalies.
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
