package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/deluxesande/shoal/internal/alert"
	"github.com/deluxesande/shoal/internal/api"
	"github.com/deluxesande/shoal/internal/config"
	"github.com/deluxesande/shoal/internal/detect"
	"github.com/deluxesande/shoal/internal/event"
	"github.com/deluxesande/shoal/internal/features"
	"github.com/deluxesande/shoal/internal/ingest"
	"github.com/deluxesande/shoal/internal/ingest/caddy"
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

func configureWebhook(endpoint string) (*alert.Webhook, error) {
	if endpoint == "" {
		return nil, nil
	}

	return alert.NewWebhook(endpoint, 5*time.Second)
}

type webhookDelivery struct {
	anomalyID string
	anomaly   detect.Anomaly
}

// runFollow follows one configured Caddy log and scores request rates in
// closed one-second bins, including quiet seconds. It prints anomaly evidence,
// saves it when dbPath is set, and queues newly saved anomalies for delivery
// when a webhook is configured.
func runFollow(configPath string, warmup time.Duration, dbPath string) error {
	source, err := config.LoadCaddySource(configPath)
	if err != nil {
		return err
	}

	webhook, err := configureWebhook(source.WebhookURL)
	if err != nil {
		return err
	}

	if webhook != nil && dbPath == "" {
		return fmt.Errorf("--db is required when webhook_url is configured")
	}

	var db *store.Store
	if dbPath != "" {
		db, err = store.Open(dbPath)
		if err != nil {
			return err
		}

		defer db.Close()
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)

	var workers sync.WaitGroup
	defer func() {
		stop()
		workers.Wait()
	}()

	var deliveries chan webhookDelivery
	if webhook != nil {
		deliveries = make(chan webhookDelivery, 16)
		workers.Go(func() {
			deliverWebhooks(ctx, webhook, db, source.ID, deliveries)
		})
	}

	records := make(chan event.Event)
	followResult := make(chan error, 1)

	workers.Go(func() {
		followResult <- ingest.FollowFile(ctx, source.Path, func(line []byte) error {
			record, err := caddy.ParseLine(line)
			if err != nil {
				return nil // Skip malformed records, as replay does.
			}

			select {
			case records <- record:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		})
	})

	const closeDelay = 2 * time.Second
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	encoder := json.NewEncoder(os.Stdout)
	emitAnomaly := func(anomaly detect.Anomaly) error {
		if db != nil {
			id, inserted, err := db.Save(source.ID, anomaly)
			if err != nil {
				return err
			}
			if inserted && deliveries != nil {
				select {
				case deliveries <- webhookDelivery{anomalyID: id, anomaly: anomaly}:
				default:
					if err := db.RecordWebhookOutcome(id, "skipped"); err != nil {
						log.Printf("source %q: %v", source.ID, err)
					}
					log.Printf("source %q: webhook queue full; anomaly saved but delivery skipped", source.ID)
				}
			}
		}

		return encoder.Encode(anomaly)
	}

	var binner features.Binner
	baseline := detect.NewBaseline(warmup)
	var gate detect.Gate

	emit := func(bin features.Bin) error {
		return printBin(bin, baseline, &gate, emitAnomaly)
	}

	for {
		select {
		case <-ctx.Done():
			return nil

		case err := <-followResult:
			if errors.Is(err, context.Canceled) {
				return nil
			}

			return err

		case record := <-records:
			err := binner.Push(record, emit)
			if errors.Is(err, features.ErrClosedBin) {
				log.Printf("source %q: skipping late record: %v", source.ID, err)
				continue
			}

			if err != nil {
				return err
			}

		case now := <-ticker.C:
			if err := binner.Advance(now.Add(-closeDelay), emit); err != nil {
				return err
			}
		}
	}
}

// deliverWebhooks attempts each queued delivery once and records its outcome.
// Cancellation stops the worker without draining the queue.
func deliverWebhooks(ctx context.Context, webhook *alert.Webhook, db *store.Store, sourceID string, deliveries <-chan webhookDelivery) {
	for {
		select {
		case <-ctx.Done():
			return

		case delivery := <-deliveries:
			if ctx.Err() != nil {
				return
			}

			status := "delivered"
			if err := webhook.Send(ctx, sourceID, delivery.anomaly); err != nil {
				if ctx.Err() != nil {
					return
				}
				status = "failed"
				log.Printf("source %q: webhook delivery failed: %v", sourceID, err)
			}

			if err := db.RecordWebhookOutcome(delivery.anomalyID, status); err != nil {
				log.Printf("source %q: %v", sourceID, err)
			}
		}
	}
}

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
