// Package store persists anomaly evidence in SQLite and reads it back for
// the CLI and local API.
package store

import (
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"github.com/deluxesande/shoal/internal/detect"
	_ "modernc.org/sqlite"
)

// Store owns a writable anomaly database opened by Open.
type Store struct {
	db *sql.DB
}

// StoredAnomaly is a saved detection with its source, timestamp, JSON evidence,
// and webhook status, if an outcome has been recorded.
type StoredAnomaly struct {
	ID            string          `json:"id"`
	SourceID      string          `json:"source_id"`
	DetectedAt    string          `json:"detected_at"`
	Feature       string          `json:"feature"`
	Evidence      json.RawMessage `json:"evidence"`
	WebhookStatus *string         `json:"webhook_status,omitempty"`
}

// Open opens a writable SQLite database and creates the anomaly and webhook
// outcome tables if needed. The caller must close the returned Store.
func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open sqlite database: %w", err)
	}

	db.SetMaxOpenConns(1)
	if _, err := db.Exec(`
         CREATE TABLE IF NOT EXISTS anomalies (
            id          TEXT PRIMARY KEY,
            source_id   TEXT NOT NULL,
            detected_at TEXT NOT NULL,
            feature     TEXT NOT NULL,
            evidence    TEXT NOT NULL
         )
      `); err != nil {
		db.Close()
		return nil, fmt.Errorf("create anomalies table: %w", err)
	}

	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS webhook_deliveries (
			anomaly_id TEXT PRIMARY KEY REFERENCES anomalies(id),
			status   TEXT NOT NULL CHECK(status IN ('delivered', 'failed', 'skipped'))
			)
	`); err != nil {
		db.Close()
		return nil, fmt.Errorf("create webhook deliveries table: %w", err)
	}
	return &Store{db: db}, nil
}

// Close releases the database connection.
func (s *Store) Close() error {
	return s.db.Close()
}

// Save stores anomaly evidence under sourceID. Saving the same source,
// feature, and pair of bin timestamps again leaves the original row intact.
// Save returns the anomaly ID and whether it inserted a new row.
func (s *Store) Save(sourceID string, anomaly detect.Anomaly) (string, bool, error) {
	first := anomaly.FirstBin.UTC().Format(time.RFC3339Nano)
	last := anomaly.LastBin.UTC().Format(time.RFC3339Nano)
	key := fmt.Sprintf("%q:%q:%s:%s", sourceID, anomaly.Feature, first, last)
	id := fmt.Sprintf("%x", sha256.Sum256([]byte(key)))

	evidence, err := json.Marshal(anomaly)
	if err != nil {
		return "", false, fmt.Errorf("encode anomaly evidence: %w", err)
	}

	result, err := s.db.Exec(`
         INSERT INTO anomalies (id, source_id, detected_at, feature, evidence)
         VALUES (?, ?, ?, ?, ?)
         ON CONFLICT(id) DO NOTHING
      `, id, sourceID, last, anomaly.Feature, string(evidence))
	if err != nil {
		return "", false, fmt.Errorf("save anomaly: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return "", false, fmt.Errorf("check save anomaly: %w", err)
	}

	return id, affected == 1, nil
}

// RecordWebhookOutcome saves the first delivered, failed, or skipped status
// for an anomaly. Later calls for the same anomaly leave that status intact.
func (s *Store) RecordWebhookOutcome(anomalyID, status string) error {
	_, err := s.db.Exec(`
		 INSERT INTO webhook_deliveries (anomaly_id, status)
		 VALUES (?, ?)
		 ON CONFLICT(anomaly_id) DO NOTHING`, anomalyID, status)
	if err != nil {
		return fmt.Errorf("record webhook outcome: %w", err)
	}

	return nil
}

// ListRecent reads up to 20 saved anomalies in descending detection-time
// order from an existing database. It does not create or modify the database.
func ListRecent(path string) ([]StoredAnomaly, error) {
	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("resolve database path: %w", err)
	}

	uriPath := filepath.ToSlash(absolutePath)
	if !strings.HasPrefix(uriPath, "/") {
		uriPath = "/" + uriPath
	}
	uri := url.URL{Scheme: "file", Path: uriPath, RawQuery: "mode=ro"}

	db, err := sql.Open("sqlite", uri.String())
	if err != nil {
		return nil, fmt.Errorf("open read-only database: %w", err)
	}
	defer db.Close()

	var hasDeliveries bool
	if err := db.QueryRow(
		`
		SELECT EXISTS (
			SELECT 1 FROM sqlite_schema
			WHERE type = 'table' AND name = 'webhook_deliveries'
		)
		`).Scan(&hasDeliveries); err != nil {
		return nil, fmt.Errorf("check webhook delivery schema: %w", err)
	}

	query := `
         SELECT id, source_id, detected_at, feature, evidence, NULL AS webhook_status
         FROM anomalies
         ORDER BY detected_at DESC, id DESC
         LIMIT 20
      `
	if hasDeliveries {
		query = `
			SELECT a.id, a.source_id, a.detected_at, a.feature, a.evidence, w.status
			FROM anomalies AS a
			LEFT JOIN webhook_deliveries AS w ON w.anomaly_id = a.id
			ORDER BY a.detected_at DESC, a.id DESC
			LIMIT 20`
	}
	rows, err := db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("query anomalies: %w", err)
	}
	defer rows.Close()

	var anomalies []StoredAnomaly
	for rows.Next() {
		var record StoredAnomaly
		var evidence string
		if err := rows.Scan(&record.ID, &record.SourceID, &record.DetectedAt, &record.Feature, &evidence, &record.WebhookStatus); err != nil {
			return nil, fmt.Errorf("scan anomaly row: %w", err)
		}
		record.Evidence = json.RawMessage(evidence)
		anomalies = append(anomalies, record)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate anomaly rows: %w", err)
	}

	return anomalies, nil
}
