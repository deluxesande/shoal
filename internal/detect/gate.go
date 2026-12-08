package detect

import "math"

const (
	alertThresholdZ      = 4.0
	alertConsecutiveBins = 2
)

type Gate struct {
	streak int
}

// Observe flags the first bin that completes a qualifying streak.
func (g *Gate) Observe(score Score) bool {
	if !score.Ready || !score.HasScore || math.Abs(score.Z) < alertThresholdZ {
		g.streak = 0
		return false
	}

	if g.streak == alertConsecutiveBins {
		return false
	}

	g.streak++
	return g.streak == alertConsecutiveBins
}
