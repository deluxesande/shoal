package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/deluxesande/shoal/internal/api"
	"github.com/deluxesande/shoal/internal/detect"
	"github.com/deluxesande/shoal/internal/event"
	"github.com/deluxesande/shoal/internal/features"
	"github.com/deluxesande/shoal/internal/ingest"
	"github.com/deluxesande/shoal/internal/store"
)

func main() {
	replayPath := flag.String("replay", "", "Path to a JSONL replay file")
	replayFormat := flag.String("replay-format", "caddy", "Replay format: caddy or flow")
	warmup := flag.Duration("warmup", 24*time.Hour, "Warmup period for baseline scoring")
	dbPath := flag.String("db", "", "Optional SQLite database for replay anomalies")
	sourceID := flag.String("source-id", "", "Stable source name; required with --db")
	list := flag.Bool("list-anomalies", false, "List the 20 most recent saved anomalies")
	serve := flag.Bool("serve", false, "Serve saved anomalies on 127.0.0.1:8080")
	flag.Parse()

	if *serve {
		if *dbPath == "" || *replayPath != "" || *list {
			fmt.Fprintln(os.Stderr, "--serve requires --db and cannot be combined with --replay or --list-anomalies")
			os.Exit(2)
		}

		if err := api.Serve(*dbPath); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	if *list {
		if *dbPath == "" || *replayPath != "" {
			fmt.Fprintln(os.Stderr, "--list-anomalies requires --db and cannot be combined with --replay")
			os.Exit(2)
		}

		if err := listAnomalies(*dbPath); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	if *replayPath == "" {
		flag.Usage()
		os.Exit(2)
	}

	if *warmup < 0 {
		fmt.Fprintln(os.Stderr, "--warmup must be non-negative")
		os.Exit(2)
	}

	if *replayFormat != "caddy" && *replayFormat != "flow" {
		fmt.Fprintln(os.Stderr, "--replay-format must be caddy or flow")
		os.Exit(2)
	}

	if *replayFormat == "flow" && *dbPath != "" {
		fmt.Fprintln(os.Stderr, "--db is not supported with --replay-format=flow")
		os.Exit(2)
	}

	if *dbPath != "" && *sourceID == "" {
		fmt.Fprintln(os.Stderr, "--source-id is required when using --db")
		os.Exit(2)
	}

	if err := runReplay(*replayPath, *replayFormat, *warmup, *dbPath, *sourceID); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func listAnomalies(path string) error {
	anomalies, err := store.ListRecent(path)
	if err != nil {
		return err
	}

	encoder := json.NewEncoder(os.Stdout)
	for _, anomaly := range anomalies {
		if err := encoder.Encode(anomaly); err != nil {
			return fmt.Errorf("print anomaly: %w", err)
		}
	}
	return nil
}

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
			if err := db.Save(sourceID, anomaly); err != nil {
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
