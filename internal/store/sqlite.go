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

type Store struct {
	db *sql.DB
}

type StoredAnomaly struct {
	ID         string          `json:"id"`
	SourceID   string          `json:"source_id"`
	DetectedAt string          `json:"detected_at"`
	Feature    string          `json:"feature"`
	Evidence   json.RawMessage `json:"evidence"`
}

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

	return &Store{db: db}, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) Save(sourceID string, anomaly detect.Anomaly) error {
	first := anomaly.FirstBin.UTC().Format(time.RFC3339Nano)
	last := anomaly.LastBin.UTC().Format(time.RFC3339Nano)
	key := fmt.Sprintf("%q:%q:%s:%s", sourceID, anomaly.Feature, first, last)
	id := fmt.Sprintf("%x", sha256.Sum256([]byte(key)))

	evidence, err := json.Marshal(anomaly)
	if err != nil {
		return fmt.Errorf("encode anomaly evidence: %w", err)
	}

	_, err = s.db.Exec(`
         INSERT INTO anomalies (id, source_id, detected_at, feature, evidence)
         VALUES (?, ?, ?, ?, ?)
         ON CONFLICT(id) DO NOTHING
      `, id, sourceID, last, anomaly.Feature, string(evidence))
	if err != nil {
		return fmt.Errorf("save anomaly: %w", err)
	}

	return nil
}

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

	rows, err := db.Query(`
         SELECT id, source_id, detected_at, feature, evidence
         FROM anomalies
         ORDER BY detected_at DESC, id DESC
         LIMIT 20
      `)
	if err != nil {
		return nil, fmt.Errorf("query anomalies: %w", err)
	}
	defer rows.Close()

	var anomalies []StoredAnomaly
	for rows.Next() {
		var record StoredAnomaly
		var evidence string
		if err := rows.Scan(&record.ID, &record.SourceID, &record.DetectedAt, &record.Feature, &evidence); err != nil {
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
