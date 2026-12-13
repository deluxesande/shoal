// Package dashboard renders the local anomaly dashboard and serves its CSS.
package dashboard

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/a-h/templ"
	"github.com/deluxesande/shoal/internal/detect"
	"github.com/deluxesande/shoal/internal/store"
)

//go:generate go run github.com/a-h/templ/cmd/templ@v0.3.1020 generate
//go:generate tailwindcss -i styles/dashboard.input.css -o styles/dashboard.css --minify

//go:embed styles/dashboard.css
var dashboardCSS []byte

type dashboardEvent struct {
	detectedAt time.Time
	source     string
	feature    string
	threshold  float64
	bins       []detect.BinEvidence
	peak       float64
}

// ServePage renders recent anomalies from dbPath.
func ServePage(w http.ResponseWriter, r *http.Request, dbPath string) {
	events, sourceCount, err := loadDashboard(dbPath)
	status := http.StatusOK
	if err != nil {
		log.Printf("load dashboard: %v", err)
		status = http.StatusInternalServerError
	}

	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'self'; base-uri 'none'; frame-ancestors 'none'")
	templ.Handler(dashboard(events, sourceCount, err != nil), templ.WithStatus(status)).ServeHTTP(w, r)
}

// ServeCSS serves the dashboard's embedded Tailwind style sheet.
func ServeCSS(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	http.ServeContent(w, r, "dashboard.css", time.Time{}, bytes.NewReader(dashboardCSS))
}

func loadDashboard(dbPath string) ([]dashboardEvent, int, error) {
	anomalies, err := store.ListRecent(dbPath)
	if err != nil {
		return nil, 0, err
	}

	events := make([]dashboardEvent, 0, len(anomalies))
	sources := make(map[string]struct{})
	for _, anomaly := range anomalies {
		detectedAt, err := time.Parse(time.RFC3339Nano, anomaly.DetectedAt)
		if err != nil {
			return nil, 0, fmt.Errorf("parse detection time: %w", err)
		}

		var evidence struct {
			Threshold *float64             `json:"threshold_z"`
			Bins      []detect.BinEvidence `json:"bins"`
		}
		if err := json.Unmarshal(anomaly.Evidence, &evidence); err != nil {
			return nil, 0, fmt.Errorf("decode anomaly evidence: %w", err)
		}
		if evidence.Threshold == nil || len(evidence.Bins) == 0 {
			return nil, 0, fmt.Errorf("incomplete anomaly evidence")
		}

		var peak float64
		for _, bin := range evidence.Bins {
			peak = max(peak, math.Abs(bin.Z))
		}
		events = append(events, dashboardEvent{
			detectedAt: detectedAt.UTC(),
			source:     anomaly.SourceID,
			feature:    anomaly.Feature,
			threshold:  *evidence.Threshold,
			bins:       evidence.Bins,
			peak:       peak,
		})
		sources[anomaly.SourceID] = struct{}{}
	}
	return events, len(sources), nil
}

func featureLabel(feature string) string {
	if feature == "request_rate" {
		return "Request rate"
	}
	return strings.ReplaceAll(feature, "_", " ")
}

func countLabel(count int, failed bool) string {
	if failed {
		return "—"
	}
	return strconv.Itoa(count)
}

func scoreLabel(z float64) string {
	if z > 0 {
		return fmt.Sprintf("+%.2f", z)
	}
	return fmt.Sprintf("%.2f", z)
}
