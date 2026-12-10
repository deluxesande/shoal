// Package genericjson normalizes flow records using Shoal's fixed JSON mapping.
package genericjson

import (
	"encoding/json"
	"fmt"
	"net/netip"
	"time"

	"github.com/deluxesande/shoal/internal/event"
)

type flowRecord struct {
	Time    string  `json:"time"`
	SrcAddr string  `json:"src_addr"`
	DstAddr string  `json:"dst_addr"`
	DstPort *uint16 `json:"dst_port"`
	Bytes   *int64  `json:"bytes"`
	Packets *int64  `json:"packets"`
}

// ParseLine reads one flow record with an RFC3339 time, source and destination
// addresses, a destination port, and non-negative bytes and packets. Missing
// counters are invalid; explicit zero counts are allowed.
func ParseLine(line []byte) (event.Event, error) {
	var record flowRecord
	if err := json.Unmarshal(line, &record); err != nil {
		return event.Event{}, fmt.Errorf("decode flow record: %w", err)
	}

	ts, err := time.Parse(time.RFC3339, record.Time)
	if err != nil {
		return event.Event{}, fmt.Errorf("flow time must be an RFC3339 timestamp")
	}

	srcIP, err := netip.ParseAddr(record.SrcAddr)
	if err != nil || srcIP.Zone() != "" {
		return event.Event{}, fmt.Errorf("flow src_addr must be an IP address without a zone")
	}

	dstIP, err := netip.ParseAddr(record.DstAddr)
	if err != nil || dstIP.Zone() != "" {
		return event.Event{}, fmt.Errorf("flow dst_addr must be an IP address without a zone")
	}

	if record.DstPort == nil {
		return event.Event{}, fmt.Errorf("flow dst_port is required")
	}

	if record.Bytes == nil || *record.Bytes < 0 {
		return event.Event{}, fmt.Errorf("flow bytes must be a non-negative byte count")
	}

	if record.Packets == nil || *record.Packets < 0 {
		return event.Event{}, fmt.Errorf("flow packets must be a non-negative packet count")
	}

	return event.Event{
		TS:       ts.UTC(),
		SrcIP:    srcIP.Unmap(),
		BytesOut: *record.Bytes,
		DstIP:    dstIP.Unmap(),
		DstPort:  *record.DstPort,
		Packets:  *record.Packets,
	}, nil
}
