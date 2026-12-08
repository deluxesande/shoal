package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/deluxesande/shoal/internal/detect"
	"github.com/deluxesande/shoal/internal/event"
	"github.com/deluxesande/shoal/internal/features"
	"github.com/deluxesande/shoal/internal/ingest"
)

func main() {
	replayPath := flag.String("replay", "", "Path to a Caddy JSONL access log")
	warmup := flag.Duration("warmup", 24*time.Hour, "Warmup period for baseline scoring")
	flag.Parse()

	if *replayPath == "" {
		flag.Usage()
		os.Exit(2)
	}

	if *warmup < 0 {
		fmt.Fprintln(os.Stderr, "--warmup must be non-negative")
		os.Exit(2)
	}

	if err := runReplay(*replayPath, *warmup); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func runReplay(path string, warmup time.Duration) error {
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open replay file: %w", err)
	}
	defer file.Close()

	var binner features.Binner
	baseline := detect.NewBaseline(warmup)
	var gate detect.Gate

	emit := func(bin features.Bin) error {
		return printBin(bin, baseline, &gate)
	}

	stats, err := ingest.ReplayCaddy(file, func(record event.Event) error {
		return binner.Push(record, emit)
	})
	if err != nil {
		return err
	}

	if bin, ok := binner.Flush(); ok {
		if err := emit(bin); err != nil {
			return err
		}
	}

	fmt.Printf("%d accepted, %d skipped\n", stats.Accepted, stats.Skipped)
	return nil
}

func printBin(bin features.Bin, baseline *detect.Baseline, gate *detect.Gate) error {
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
	return json.NewEncoder(os.Stdout).Encode(anomaly)
}
