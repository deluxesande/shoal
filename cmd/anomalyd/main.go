package main

import (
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
	flag.Parse()

	if *replayPath == "" {
		flag.Usage()
		os.Exit(2)
	}

	if err := runReplay(*replayPath); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func runReplay(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open replay file: %w", err)
	}
	defer file.Close()

	var binner features.Binner
	var baseline detect.Baseline
	stats, err := ingest.ReplayCaddy(file, func(record event.Event) error {
		bin, closed, err := binner.Push(record)
		if err != nil {
			return err
		}
		if !closed {
			return nil
		}

		return printBin(bin, &baseline)
	})
	if err != nil {
		return err
	}

	if bin, ok := binner.Flush(); ok {
		if err := printBin(bin, &baseline); err != nil {
			return err
		}
	}

	fmt.Printf("%d accepted, %d skipped\n", stats.Accepted, stats.Skipped)
	return nil
}

func printBin(bin features.Bin, baseline *detect.Baseline) error {
	http := bin.HTTPFeatures()
	zText := "n/a"
	if z, scored := baseline.Observe(http.RequestRate); scored {
		zText = fmt.Sprintf("%.2f", z)
	}

	_, err := fmt.Printf("%s: %d requests, request_rate=%.2f/s, error_4xx_ratio=%.2f, request_rate_z=%s\n",
		bin.Start.Format(time.RFC3339),
		bin.Count,
		http.RequestRate,
		http.Error4xxRatio,
		zText,
	)
	return err
}
