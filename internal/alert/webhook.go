// Package alert sends live anomaly evidence to an HTTP webhook.
package alert

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/deluxesande/shoal/internal/detect"
)

// Webhook posts anomaly evidence to a single endpoint.
type Webhook struct {
	endpoint string
	client   *http.Client
}

// NewWebhook requires an absolute HTTP or HTTPS URL and a positive timeout.
// Requests do not follow redirects.
func NewWebhook(endpoint string, timeout time.Duration) (*Webhook, error) {
	parsed, err := url.Parse(endpoint)
	if err != nil || parsed.Hostname() == "" || parsed.Scheme != "http" && parsed.Scheme != "https" {
		return nil, fmt.Errorf("webhook endpoint must be an absolute HTTP or HTTPS URL")
	}
	if timeout <= 0 {
		return nil, fmt.Errorf("webhook timeout must be positive")
	}
	return &Webhook{
		endpoint: parsed.String(),
		client: &http.Client{Timeout: timeout, CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		}},
	}, nil
}

// Send posts the source ID and anomaly as JSON. Only a 2xx response counts
// as success. Send does not retry.
func (w *Webhook) Send(ctx context.Context, sourceID string, anomaly detect.Anomaly) error {
	payload := struct {
		SourceID string         `json:"source_id"`
		Anomaly  detect.Anomaly `json:"anomaly"`
	}{
		SourceID: sourceID,
		Anomaly:  anomaly,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("encode webhook payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, w.endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create webhook request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := w.client.Do(req)
	if err != nil {
		// The URL can contain a secret; report the underlying error instead
		if urlErr, ok := err.(*url.Error); ok {
			err = urlErr.Err
		}
		return fmt.Errorf("send webhook: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("webhook returned status %d", resp.StatusCode)
	}

	return nil
}
