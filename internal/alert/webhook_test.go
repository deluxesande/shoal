// SPDX-License-Identifier: Apache-2.0

package alert_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/deluxesande/shoal/internal/alert"
	"github.com/deluxesande/shoal/internal/detect"
)

func TestWebhookSendsAnomalyJSON(t *testing.T) {
	at := time.Date(2026, time.January, 1, 12, 0, 0, 0, time.UTC)
	want := detect.Anomaly{
		Feature:         "request_rate",
		FirstBin:        at,
		LastBin:         at.Add(time.Second),
		Threshold:       4,
		ConsecutiveBins: 2,
		CooldownSeconds: 900,
		Bins: [2]detect.BinEvidence{
			{Start: at, Value: 20, Z: 12},
			{Start: at.Add(time.Second), Value: 20, Z: 9},
		},
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %q, want POST", r.Method)
		}
		if got := r.Header.Get("Content-Type"); got != "application/json" {
			t.Errorf("Content-Type = %q, want application/json", got)
		}

		var got struct {
			SourceID string         `json:"source_id"`
			Anomaly  detect.Anomaly `json:"anomaly"`
		}
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&got); err != nil {
			t.Errorf("decode webhook payload: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if got.SourceID != "edge" || got.Anomaly != want {
			t.Errorf("payload = %+v, want source edge and anomaly %+v", got, want)
		}

		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	webhook, err := alert.NewWebhook(server.URL, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if err := webhook.Send(context.Background(), "edge", want); err != nil {
		t.Fatalf("send webhook: %v", err)
	}
}

func TestWebhookRejectsNon2xxResponses(t *testing.T) {
	for _, status := range []int{http.StatusFound, http.StatusInternalServerError} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/redirect-target" {
					t.Error("webhook followed a redirect")
					w.WriteHeader(http.StatusNoContent)
					return
				}
				if status == http.StatusFound {
					w.Header().Set("Location", "/redirect-target")
				}
				w.WriteHeader(status)
			}))
			defer server.Close()

			webhook, err := alert.NewWebhook(server.URL, 5*time.Second)
			if err != nil {
				t.Fatal(err)
			}
			err = webhook.Send(context.Background(), "edge", detect.Anomaly{})
			wantCode := strconv.Itoa(status)
			if err == nil || !strings.Contains(err.Error(), wantCode) {
				t.Fatalf("Send error = %v, want error containing status code %s", err, wantCode)
			}
		})
	}
}
