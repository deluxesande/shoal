package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/deluxesande/shoal/internal/api"
	"github.com/deluxesande/shoal/internal/config"
	"github.com/deluxesande/shoal/internal/store"
)

func main() {
	replayPath := flag.String("replay", "", "Path to a JSONL replay file")
	replayFormat := flag.String("replay-format", "caddy", "Replay format: caddy or flow")
	warmup := flag.Duration("warmup", 24*time.Hour, "Warmup period for baseline scoring")
	dbPath := flag.String("db", "", "Optional SQLite database for replay anomalies")
	sourceID := flag.String("source-id", "", "Stable source name; required with --db")
	list := flag.Bool("list-anomalies", false, "List the 20 most recent saved anomalies")
	serve := flag.Bool("serve", false, "Serve the anomaly dashboard and API on 127.0.0.1:8080")
	checkConfig := flag.String("check-config", "", "Validate a Caddy source YAML config and exit")
	followConfig := flag.String("follow-config", "", "Follow the Caddy access log named in a YAML config")
	flag.Parse()

	if *followConfig != "" {
		if *checkConfig != "" || *replayPath != "" || *list || *serve {
			fmt.Fprintln(os.Stderr, "--follow-config cannot be combined with --check-config, --replay, --serve, --list-anomalies")
			os.Exit(2)
		}

		if *sourceID != "" {
			fmt.Fprintln(os.Stderr, "--follow-config uses the source id from YAML; omit --source-id")
			os.Exit(2)
		}

		if err := runFollow(*followConfig, *warmup, *dbPath); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	if *checkConfig != "" {
		if *replayPath != "" || *list || *serve || *dbPath != "" {
			fmt.Fprintln(os.Stderr, "--check-config cannot be combined with --replay, --serve, --list-anomalies, or --db")
			os.Exit(2)
		}

		source, err := config.LoadCaddySource(*checkConfig)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}

		if _, err := configureWebhook(source.WebhookURL); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}

		fmt.Printf("Config OK: source %q reads %q\n", source.ID, source.Path)
		return
	}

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
