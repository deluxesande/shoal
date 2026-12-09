package ingest

import (
	"bufio"
	"fmt"
	"io"

	"github.com/deluxesande/shoal/internal/event"
	"github.com/deluxesande/shoal/internal/ingest/caddy"
	"github.com/deluxesande/shoal/internal/ingest/genericjson"
)

type ReplayStats struct {
	Accepted int
	Skipped  int
}

func ReplayCaddy(r io.Reader, consume func(event.Event) error) (ReplayStats, error) {
	return replay(r, caddy.ParseLine, consume)
}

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
