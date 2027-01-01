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

// BinEvidence records the observed value and z-score for a qualifying bin.
type BinEvidence struct {
	Start time.Time `json:"start"`
	Value float64   `json:"value"`
	Z     float64   `json:"z"`
}

// Anomaly describes a qualifying streak and the thresholds that produced it.
type Anomaly struct {
	Feature         string                            `json:"feature"`
	FirstBin        time.Time                         `json:"first_bin"`
	LastBin         time.Time                         `json:"last_bin"`
	Threshold       float64                           `json:"threshold_z"`
	ConsecutiveBins int                               `json:"consecutive_bins"`
	CooldownSeconds int                               `json:"cooldown_seconds"`
	Bins            [alertConsecutiveBins]BinEvidence `json:"bins"`
}

// Gate tracks qualifying request-rate bins and cooldown for one stream.
// Its zero value is ready to use.
type Gate struct {
	streak    int
	lastAlert time.Time
	bins      [alertConsecutiveBins]BinEvidence
}

// Observe takes one bin at a time in order, including empty bins. It reports
// an anomaly on the second consecutive ready bin with |Z| >= 4, unless the
// 15-minute cooldown is active. A streak suppressed by cooldown cannot alert
// later; a non-qualifying bin must reset it first.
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
		LastBin:         at,
		Threshold:       alertThresholdZ,
		ConsecutiveBins: alertConsecutiveBins,
		CooldownSeconds: int(alertCoolDown.Seconds()),
		Bins:            g.bins,
	}, true
}

// ResetStreak forgets a partial streak but keeps the cooldown.
func (g *Gate) ResetStreak() {
	g.streak = 0
}
