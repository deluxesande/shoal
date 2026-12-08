// SPDX-License-Identifier: Apache-2.0

package caddy_test

import (
	"bufio"
	"net/netip"
	"os"
	"testing"
	"time"

	"github.com/deluxesande/shoal/internal/event"
	"github.com/deluxesande/shoal/internal/ingest/caddy"
)

func TestParseLineNormalizesAccessLog(t *testing.T) {
	fixture, err := os.Open("../../../testdata/replay/caddy.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer fixture.Close()

	line, err := bufio.NewReader(fixture).ReadBytes('\n')
	if err != nil {
		t.Fatal(err)
	}

	got, err := caddy.ParseLine(line)
	if err != nil {
		t.Fatal(err)
	}

	want := event.Event{
		TS:       time.Date(2025, time.November, 14, 2, 20, 12, 123_000_000, time.UTC),
		SrcIP:    netip.MustParseAddr("203.0.113.42"),
		Method:   "GET",
		Path:     "/docs",
		Status:   200,
		BytesOut: 1234,
	}
	if got != want {
		t.Errorf("ParseLine() = %+v, want %+v", got, want)
	}
}

func TestParseLineRejectsInvalidRecords(t *testing.T) {
	for _, tc := range []struct {
		name string
		line string
	}{
		{"partial JSON", `{"ts":1763086812.123`},
		{"missing timestamp", `{"request":{"client_ip":"203.0.113.42","method":"GET","uri":"/"},"status":200,"size":0}`},
		{"missing size", `{"ts":1763086812,"request":{"client_ip":"203.0.113.42","method":"GET","uri":"/"},"status":200}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := caddy.ParseLine([]byte(tc.line)); err == nil {
				t.Fatal("ParseLine() accepted an invalid record")
			}
		})
	}
}
