package detect

import (
	"math"
	"time"
)

const (
	alertThresholdZ      = 4.0
	alertConsecutiveBins = 2
	alertCoolDown        = 15 * time.Minute
)

type BinEvidence struct {
	Start time.Time `json:"start"`
	Value float64   `json:"value"`
	Z     float64   `json:"z"`
}

type Anomaly struct {
	Feature         string                            `json:"feature"`
	FirstBin        time.Time                         `json:"first_bin"`
	LastBing        time.Time                         `json:"last_bin"`
	Threshold       float64                           `json:"threshold_z"`
	ConsecutiveBins int                               `json:"consecutive_bins"`
	CooldownSeconds int                               `json:"cooldown_seconds"`
	Bins            [alertConsecutiveBins]BinEvidence `json:"bins"`
}

type Gate struct {
	streak    int
	lastAlert time.Time
	bins      [alertConsecutiveBins]BinEvidence
}

// Observe flags the first bin that completes a qualifying streak.
func (g *Gate) Observe(at time.Time, requestRate float64, score Score) (Anomaly, bool) {
	if !score.Ready || !score.HasScore || math.Abs(score.Z) < alertThresholdZ {
		g.streak = 0
		return Anomaly{}, false
	}

	if g.streak == alertConsecutiveBins {
		return Anomaly{}, false
	}

	g.bins[g.streak] = BinEvidence{
		Start: at,
		Value: requestRate,
		Z:     score.Z,
	}
	g.streak++

	if g.streak < alertConsecutiveBins {
		return Anomaly{}, false
	}

	if !g.lastAlert.IsZero() && at.Sub(g.lastAlert) < alertCoolDown {
		return Anomaly{}, false
	}

	g.lastAlert = at
	return Anomaly{
		Feature:         "request_rate",
		FirstBin:        g.bins[0].Start,
		LastBing:        at,
		Threshold:       alertThresholdZ,
		ConsecutiveBins: alertConsecutiveBins,
		CooldownSeconds: int(alertCoolDown.Seconds()),
		Bins:            g.bins,
	}, true
}
