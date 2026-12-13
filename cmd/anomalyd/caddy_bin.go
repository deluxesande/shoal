package main

import (
	"fmt"
	"time"

	"github.com/deluxesande/shoal/internal/detect"
	"github.com/deluxesande/shoal/internal/features"
)

func printBin(bin features.Bin, baseline *detect.Baseline, gate *detect.Gate, emitAnomaly func(detect.Anomaly) error) error {
	http := bin.HTTPFeatures()

	errorRatio := "n/a"
	if http.HasError4xxRatio {
		errorRatio = fmt.Sprintf("%.2f", http.Error4xxRatio)
	}

	score := baseline.Observe(bin.Start, http.RequestRate)
	anomaly, wouldAlert := gate.Observe(bin.Start, http.RequestRate, score)

	zText := "n/a"
	if score.HasScore {
		zText = fmt.Sprintf("%.2f", score.Z)
	}

	state := "warming up"
	if score.Ready {
		state = "ready"
	}

	_, err := fmt.Printf(
		"%s: %d requests, request_rate=%.2f/s, error_4xx_ratio=%s, request_rate_z=%s, baseline=%s, would_alert=%t\n",
		bin.Start.Format(time.RFC3339),
		bin.Count,
		http.RequestRate,
		errorRatio,
		zText,
		state,
		wouldAlert,
	)

	if err != nil {
		return err
	}

	if !wouldAlert {
		return nil
	}
	return emitAnomaly(anomaly)
}
