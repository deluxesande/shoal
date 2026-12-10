// SPDX-License-Identifier: Apache-2.0

// Package event defines the record shared by source parsers and the binner.
package event

import (
	"net/netip"
	"time"
)

// Event is one normalized HTTP request or network flow record.
// Both record types set TS, SrcIP, and BytesOut. HTTP records set Method, Path,
// and Status; flow records set DstIP, DstPort, and Packets. Fields that do not
// apply to the source are left at their zero values.
type Event struct {
	TS       time.Time
	SrcIP    netip.Addr
	Method   string
	Path     string
	Status   int
	BytesOut int64

	DstIP   netip.Addr
	DstPort uint16
	Packets int64
}
