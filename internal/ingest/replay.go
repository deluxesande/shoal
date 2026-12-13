// Package ingest delivers records from finite replay inputs and follows
// new lines in live log files, including files replaced during rotation.
package ingest

import (
	"bufio"
	"fmt"
	"io"

	"github.com/deluxesande/shoal/internal/event"
	"github.com/deluxesande/shoal/internal/ingest/caddy"
	"github.com/deluxesande/shoal/internal/ingest/genericjson"
)

// ReplayStats counts successfully parsed and skipped lines. A parsed line
// counts as accepted even if the consumer then returns an error.
type ReplayStats struct {
	Accepted int
	Skipped  int
}

// ReplayCaddy reads Caddy JSONL in file order and calls consume for each valid
// event. It counts malformed records as skipped and stops on a read error
// or an error from consume.
func ReplayCaddy(r io.Reader, consume func(event.Event) error) (ReplayStats, error) {
	return replay(r, caddy.ParseLine, consume)
}

// ReplayFlow reads flow JSONL using Shoal's fixed field mapping. Like
// ReplayCaddy, it skips invalid lines and stops on a read or consumer error.
func ReplayFlow(r io.Reader, consume func(event.Event) error) (ReplayStats, error) {
	return replay(r, genericjson.ParseLine, consume)
}

func replay(r io.Reader, parseLine func([]byte) (event.Event, error), consume func(event.Event) error) (ReplayStats, error) {
	var stats ReplayStats
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	for line := 1; scanner.Scan(); line++ {
		record, err := parseLine(scanner.Bytes())
		if err != nil {
			stats.Skipped++
			continue
		}
		stats.Accepted++

		if err := consume(record); err != nil {
			return stats, fmt.Errorf("process replay line %d: %w", line, err)
		}
	}

	if err := scanner.Err(); err != nil {
		return stats, fmt.Errorf("error reading input: %w", err)
	}

	return stats, nil
}
