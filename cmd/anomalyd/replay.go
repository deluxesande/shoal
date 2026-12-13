package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/deluxesande/shoal/internal/detect"
	"github.com/deluxesande/shoal/internal/event"
	"github.com/deluxesande/shoal/internal/features"
	"github.com/deluxesande/shoal/internal/ingest"
	"github.com/deluxesande/shoal/internal/store"
)

// runReplay processes a finite JSONL file in event time. Caddy replay scores
// request rates and can persist anomalies; flow replay prints per-second totals.
func runReplay(path string, format string, warmup time.Duration, dbPath, sourceID string) error {
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open replay file: %w", err)
	}
	defer file.Close()

	var db *store.Store
	if dbPath != "" {
		db, err = store.Open(dbPath)
		if err != nil {
			return err
		}
		defer db.Close()
	}

	emitAnomaly := func(anomaly detect.Anomaly) error {
		if db != nil {
			if _, _, err := db.Save(sourceID, anomaly); err != nil {
				return err
			}
		}

		return json.NewEncoder(os.Stdout).Encode(anomaly)
	}

	var binner features.Binner
	baseline := detect.NewBaseline(warmup)
	var gate detect.Gate

	replay := ingest.ReplayCaddy
	if format == "flow" {
		replay = ingest.ReplayFlow
	}

	emit := func(bin features.Bin) error {
		if format == "flow" {
			_, err := fmt.Fprintf(os.Stdout, "%s: %d flows, %d bytes, %d packets\n", bin.Start.Format(time.RFC3339), bin.Count, bin.BytesOut, bin.Packets)
			return err
		}
		return printBin(bin, baseline, &gate, emitAnomaly)
	}

	stats, err := replay(file, func(record event.Event) error {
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
