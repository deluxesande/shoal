// SPDX-License-Identifier: Apache-2.0

package event

import (
	"net/netip"
	"time"
)

// Event is a normalized source record. The first slice covers HTTP access logs.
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
