// SPDX-License-Identifier: Apache-2.0

package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/deluxesande/shoal/internal/event"
	"github.com/deluxesande/shoal/internal/features"
	"github.com/deluxesande/shoal/internal/ingest"
)

func main() {
	replayPath := flag.String("replay", "", "Path to a Caddy JSONL access log")
	flag.Parse()

	if *replayPath == "" {
		flag.Usage()
		os.Exit(2)
	}

	if err := runReplay(*replayPath); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func runReplay(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open replay file: %w", err)
	}
	defer file.Close()

	var binner features.Binner
	stats, err := ingest.ReplayCaddy(file, func(record event.Event) error {
		bin, closed, err := binner.Push(record.TS)
		if err != nil {
			return err
		}
		if !closed {
			return nil
		}

		return printBin(bin)
	})
	if err != nil {
		return err
	}

	if bin, ok := binner.Flush(); ok {
		if err := printBin(bin); err != nil {
			return err
		}
	}

	fmt.Printf("%d accepted, %d skipped\n", stats.Accepted, stats.Skipped)
	return nil
}

func printBin(bin features.Bin) error {
	_, err := fmt.Printf("%s: %d\n", bin.Start.Format(time.RFC3339), bin.Count)
	return err
}
