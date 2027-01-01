package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/deluxesande/shoal/internal/alert"
	"github.com/deluxesande/shoal/internal/config"
	"github.com/deluxesande/shoal/internal/detect"
	"github.com/deluxesande/shoal/internal/event"
	"github.com/deluxesande/shoal/internal/features"
	"github.com/deluxesande/shoal/internal/ingest"
	"github.com/deluxesande/shoal/internal/ingest/caddy"
	"github.com/deluxesande/shoal/internal/store"
)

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
			const maxClockSkew = time.Minute

			// Skip records that are too far in the future, which can happen when the system clock is adjusted backwards.
			if record.TS.After(time.Now().Add(maxClockSkew)) {
				log.Printf("source %q: skipping record from the future: %v", source.ID, record.TS)
				continue
			}

			err := binner.Push(record, emit)
			if errors.Is(err, features.ErrGapTooLarge) {
				log.Printf("source %q: restarting bins after a long pause: %v", source.ID, err)
				binner.Reset()
				gate.ResetStreak()
				err = binner.Push(record, emit)
			}

			if errors.Is(err, features.ErrClosedBin) {
				log.Printf("source %q: skipping late record: %v", source.ID, err)
				continue
			}

			if err != nil {
				return err
			}

		case now := <-ticker.C:
			err := binner.Advance(now.Add(-closeDelay), emit)
			if errors.Is(err, features.ErrGapTooLarge) {
				log.Printf("source %q: restarting bins after a long pause: %v", source.ID, err)
				binner.Reset()
				gate.ResetStreak()
				continue
			}

			if err != nil {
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
