package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/deluxesande/shoal/internal/detect"
	"github.com/deluxesande/shoal/internal/store"
)

func TestDashboardAndAPI(t *testing.T) {
	path := filepath.Join(t.TempDir(), "anomalies.db")
	db, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	handler := newHandler(path)

	t.Run("empty database", func(t *testing.T) {
		page := request(t, handler, localAddress, "/", http.StatusOK)
		if !strings.Contains(page.Body.String(), "No anomalies saved yet") || !strings.Contains(page.Body.String(), `data-reicon="inbox" aria-hidden="true"`) {
			t.Fatal("expected the dashboard empty state")
		}
		api := request(t, handler, localAddress, "/api/events", http.StatusOK)
		if api.Body.String() != "[]" {
			t.Fatalf("empty API response = %q, want []", api.Body.String())
		}
	})

	start := time.Date(2026, 1, 10, 14, 20, 0, 0, time.UTC)
	const source = "<edge>&"
	var gate detect.Gate
	gate.Observe(start, 24, detect.Score{Ready: true, HasScore: true, Z: 5.5})
	anomaly, ok := gate.Observe(start.Add(time.Second), 1, detect.Score{Ready: true, HasScore: true, Z: -8.25})
	if !ok {
		t.Fatal("expected a qualifying anomaly")
	}
	id, inserted, err := db.Save(source, anomaly)
	if err != nil || !inserted {
		t.Fatalf("save anomaly: inserted=%t, err=%v", inserted, err)
	}

	t.Run("renders evidence and escapes source", func(t *testing.T) {
		response := request(t, handler, localAddress, "/", http.StatusOK)
		if got := response.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/html") {
			t.Fatalf("Content-Type = %q, want HTML", got)
		}
		if got := response.Header().Get("Content-Security-Policy"); !strings.Contains(got, "default-src 'none'") {
			t.Fatalf("Content-Security-Policy = %q, want scripts disabled", got)
		}
		body := response.Body.String()
		for _, text := range []string{"/assets/dashboard.css", "&lt;edge&gt;&amp;", "14:20:01", "Request rate", "Qualifying bins", "+5.50", "-8.25", "±4.0", "24.00", `data-reicon="restart" aria-hidden="true"`, `data-reicon="chevron-down" aria-hidden="true"`} {
			if !strings.Contains(body, text) {
				t.Errorf("dashboard missing %q", text)
			}
		}
		if strings.Contains(body, source) || strings.Contains(body, "<script") {
			t.Error("dashboard contains raw source text or scripts")
		}
	})

	t.Run("preserves JSON API", func(t *testing.T) {
		response := request(t, handler, localAddress, "/api/events", http.StatusOK)
		var events []store.StoredAnomaly
		if err := json.Unmarshal(response.Body.Bytes(), &events); err != nil {
			t.Fatal(err)
		}
		if len(events) != 1 || events[0].ID != id || events[0].SourceID != source {
			t.Fatalf("unexpected API response: %s", response.Body.String())
		}
	})

	t.Run("serves embedded CSS", func(t *testing.T) {
		response := request(t, handler, localAddress, "/assets/dashboard.css", http.StatusOK)
		if got := response.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/css") {
			t.Fatalf("Content-Type = %q, want CSS", got)
		}
		if !strings.Contains(response.Body.String(), ".bg-canvas") {
			t.Fatal("missing expected Tailwind utility in embedded stylesheet")
		}
	})

	t.Run("keeps routes local", func(t *testing.T) {
		for _, path := range []string{"/", "/api/events", "/assets/dashboard.css"} {
			request(t, handler, "other.example:8080", path, http.StatusForbidden)
		}
		request(t, handler, localAddress, "/missing", http.StatusNotFound)
	})
}

func TestDashboardMissingDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.db")
	handler := newHandler(path)
	response := request(t, handler, localAddress, "/", http.StatusInternalServerError)
	body := response.Body.String()
	if !strings.Contains(body, "Couldn’t load anomalies") || strings.Contains(body, path) {
		t.Fatal("expected a user-facing error without the database path")
	}
	if !strings.Contains(body, `data-reicon="alert-circle" aria-hidden="true"`) {
		t.Fatal("expected a decorative error icon")
	}
	request(t, handler, localAddress, "/api/events", http.StatusInternalServerError)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("read-only server must not create the database, stat error = %v", err)
	}
}

func request(t *testing.T, handler http.Handler, host, path string, wantStatus int) *httptest.ResponseRecorder {
	t.Helper()
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "http://"+host+path, nil))
	if response.Code != wantStatus {
		t.Fatalf("GET %s: status = %d, want %d", path, response.Code, wantStatus)
	}
	return response
}
