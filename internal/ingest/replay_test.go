package ingest

import (
	"strings"
	"testing"

	"github.com/deluxesande/shoal/internal/event"
)

func TestReplayFlowSkipsMalformedLine(t *testing.T) {
	input := strings.NewReader(`{"time":"2026-01-01T00:00:00Z","src_addr":"192.0.2.10","dst_addr":"198.51.100.20","dst_port":443,"bytes":0,"packets":3}
{"time":
{"time":"2026-01-01T00:00:02Z","src_addr":"192.0.2.10","dst_addr":"198.51.100.20","dst_port":443,"bytes":120,"packets":5}`)

	var records []event.Event
	stats, err := ReplayFlow(input, func(record event.Event) error {
		records = append(records, record)
		return nil
	})
	if err != nil {
		t.Fatalf("ReplayFlow returned an error: %v", err)
	}

	if want := (ReplayStats{Accepted: 2, Skipped: 1}); stats != want {
		t.Errorf("stats = %+v, want %+v", stats, want)
	}
	if len(records) != 2 {
		t.Fatalf("received %d events, want 2", len(records))
	}

	if records[0].BytesOut != 0 || records[0].Packets != 3 {
		t.Errorf("first event: got %d bytes and %d packets, want 0 and 3",
			records[0].BytesOut, records[0].Packets)
	}
	if records[1].BytesOut != 120 || records[1].Packets != 5 {
		t.Errorf("second event: got %d bytes and %d packets, want 120 and 5",
			records[1].BytesOut, records[1].Packets)
	}
}
