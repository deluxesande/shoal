package ingest

import (
	"bufio"
	"fmt"
	"io"

	"github.com/deluxesande/shoal/internal/ingest/caddy"
)

type ReplayStats struct {
	Accepted int
	Skipped  int
}

func ReplayCaddy(r io.Reader) (ReplayStats, error) {
	var stats ReplayStats
	scanner := bufio.NewScanner(r)

	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	for scanner.Scan() {
		if _, err := caddy.ParseLine(scanner.Bytes()); err != nil {
			stats.Skipped++
			continue
		}
		stats.Accepted++
	}

	if err := scanner.Err(); err != nil {
		return stats, fmt.Errorf("error reading input: %w", err)
	}

	return stats, nil
}
