// SPDX-License-Identifier: Apache-2.0

package features_test

import (
	"errors"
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

func TestBinnerAdvanceEmitsQuietSeconds(t *testing.T) {
	start := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	var binner features.Binner
	var bins []features.Bin

	emit := func(bin features.Bin) error {
		bins = append(bins, bin)
		return nil
	}

	for _, offset := range []time.Duration{100 * time.Millisecond, 800 * time.Millisecond} {
		record := event.Event{TS: start.Add(offset)}
		if err := binner.Push(record, emit); err != nil {
			t.Fatalf("push record: %v", err)
		}
	}

	cutoff := start.Add(3*time.Second + 500*time.Millisecond)
	if err := binner.Advance(cutoff, emit); err != nil {
		t.Fatalf("advance binner: %v", err)
	}

	want := []features.Bin{
		{Start: start, Count: 2},
		{Start: start.Add(time.Second), Count: 0},
		{Start: start.Add(2 * time.Second), Count: 0},
	}
	if len(bins) != len(want) {
		t.Fatalf("got %d bins, want %d", len(bins), len(want))
	}
	for i, bin := range bins {
		if !bin.Start.Equal(want[i].Start) || bin.Count != want[i].Count {
			t.Errorf("bin %d: got %+v, want %+v", i, bin, want[i])
		}
	}

	if err := binner.Advance(cutoff, emit); err != nil {
		t.Fatalf("advance to the same cutoff: %v", err)
	}
	if len(bins) != len(want) {
		t.Errorf("advancing twice emitted duplicates: got %d bins, want %d", len(bins), len(want))
	}
}

func TestBinnerRecoversFromLongGap(t *testing.T) {
	start := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	wake := start.Add(2 * time.Hour)
	var bins []features.Bin
	emit := func(bin features.Bin) error {
		bins = append(bins, bin)
		return nil
	}

	var binner features.Binner
	if err := binner.Push(event.Event{TS: start}, emit); err != nil {
		t.Fatalf("push first record: %v", err)
	}
	if err := binner.Advance(wake, emit); !errors.Is(err, features.ErrGapTooLarge) {
		t.Fatalf("got error %v, want ErrGapTooLarge", err)
	}

	binner.Reset()
	if err := binner.Push(event.Event{TS: wake}, emit); err != nil {
		t.Fatalf("push after reset: %v", err)
	}
	if len(bins) != 0 {
		t.Errorf("got %d bins across the gap, want 0", len(bins))
	}
}
