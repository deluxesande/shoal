// SPDX-License-Identifier: Apache-2.0

// Package caddy normalizes Caddy JSON access logs into HTTP events.
package caddy

import (
	"encoding/json"
	"fmt"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"github.com/deluxesande/shoal/internal/event"
)

type accessLog struct {
	TS      json.RawMessage `json:"ts"`
	Request struct {
		ClientIP string `json:"client_ip"`
		Method   string `json:"method"`
		URI      string `json:"uri"`
	} `json:"request"`
	Size   *int64 `json:"size"`
	Status int    `json:"status"`
}

// ParseLine validates and converts one Caddy JSON access log line into an
// HTTP event. It uses request.client_ip as the source address and removes
// the query string from the request path.
func ParseLine(line []byte) (event.Event, error) {
	var record accessLog
	if err := json.Unmarshal(line, &record); err != nil {
		return event.Event{}, fmt.Errorf("decode Caddy access log: %w", err)
	}

	ts, err := parseTimestamp(record.TS)
	if err != nil {
		return event.Event{}, fmt.Errorf("parse Caddy ts: %w", err)
	}

	ip, err := netip.ParseAddr(record.Request.ClientIP)
	if err != nil || ip.Zone() != "" {
		return event.Event{}, fmt.Errorf("Caddy request.client_ip must be an IP address")
	}

	// Drop query strings before they reach the event pipeline.
	path, _, _ := strings.Cut(record.Request.URI, "?")
	if record.Request.Method == "" || path == "" {
		return event.Event{}, fmt.Errorf("Caddy request.method and request.uri are required")
	}
	if record.Status < 100 || record.Status > 599 {
		return event.Event{}, fmt.Errorf("Caddy status must be an HTTP status code")
	}
	if record.Size == nil || *record.Size < 0 {
		return event.Event{}, fmt.Errorf("Caddy size must be a non-negative byte count")
	}

	return event.Event{
		TS:       ts,
		SrcIP:    ip.Unmap(),
		Method:   record.Request.Method,
		Path:     path,
		Status:   record.Status,
		BytesOut: *record.Size,
	}, nil
}

func parseTimestamp(value json.RawMessage) (time.Time, error) {
	// Split decimal Unix seconds to preserve the fraction without float rounding.
	whole, fraction, hasFraction := strings.Cut(string(value), ".")
	seconds, err := strconv.ParseInt(whole, 10, 64)
	if err != nil {
		return time.Time{}, fmt.Errorf("expected decimal Unix seconds")
	}
	if !hasFraction {
		return time.Unix(seconds, 0).UTC(), nil
	}

	subsecond, err := time.ParseDuration("0." + fraction + "s")
	if err != nil {
		return time.Time{}, fmt.Errorf("expected decimal Unix seconds")
	}
	if strings.HasPrefix(whole, "-") {
		subsecond = -subsecond
	}
	return time.Unix(seconds, subsecond.Nanoseconds()).UTC(), nil
}
