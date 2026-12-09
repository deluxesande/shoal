// SPDX-License-Identifier: Apache-2.0

package features_test

import (
	"testing"
	"time"

	"github.com/deluxesande/shoal/internal/event"
	"github.com/deluxesande/shoal/internal/features"
)

func TestBinnerSumsFlowTotals(t *testing.T) {
	start := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	records := []event.Event{
		{TS: start.Add(100 * time.Millisecond), BytesOut: 100, Packets: 2},
		{TS: start.Add(800 * time.Millisecond), BytesOut: 50, Packets: 1},
		{TS: start.Add(2 * time.Second), BytesOut: 30, Packets: 1},
	}

	var binner features.Binner
	var bins []features.Bin
	for _, record := range records {
		if err := binner.Push(record, func(bin features.Bin) error {
			bins = append(bins, bin)
			return nil
		}); err != nil {
			t.Fatalf("push record: %v", err)
		}
	}

	if len(bins) != 2 {
		t.Fatalf("got %d bins before Flush, want 2", len(bins))
	}
	last, ok := binner.Flush()
	if !ok {
		t.Fatal("Flush did not return the final bin")
	}
	bins = append(bins, last)

	want := []features.Bin{
		{Start: start, Count: 2, BytesOut: 150, Packets: 3},
		{Start: start.Add(time.Second)},
		{Start: start.Add(2 * time.Second), Count: 1, BytesOut: 30, Packets: 1},
	}
	for i, got := range bins {
		if !got.Start.Equal(want[i].Start) || got.Count != want[i].Count ||
			got.BytesOut != want[i].BytesOut || got.Packets != want[i].Packets {
			t.Errorf("bin %d: got %+v, want %+v", i, got, want[i])
		}
	}
}
