package detect

import "math"

const baselineAlpha = 0.01

type Baseline struct {
	initialized bool
	mean        float64
	variance    float64
}

// Observe scores a value against the prior baseline, then updates it.
// The first value initializes the baseline and has no score.
func (b *Baseline) Observe(value float64) (z float64, scored bool) {
	if !b.initialized {
		b.mean = value
		b.initialized = true
		return 0, false
	}

	// Score first. The floor keeps steady traffic from causing division by zero.
	delta := value - b.mean
	sigma := max(math.Sqrt(b.variance), 0.01*math.Abs(b.mean), 1e-9)
	z = min(12.0, max(-12.0, delta/sigma))

	// Update the baseline.
	b.mean += baselineAlpha * delta
	b.variance = (1 - baselineAlpha) * (b.variance + baselineAlpha*delta*delta)

	return z, true
}
