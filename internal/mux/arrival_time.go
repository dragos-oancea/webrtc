// SPDX-FileCopyrightText: 2026 The Pion community <https://pion.ly>
// SPDX-License-Identifier: MIT

package mux

import (
	"time"

	"github.com/pion/transport/v5/packetio"
)

type attributeKey uint8

const arrivalTimeKey attributeKey = iota

// ArrivalTimeFromAttributes returns when the Mux read the packet from the ICE transport.
func ArrivalTimeFromAttributes(attrs packetio.Attributes) (time.Time, bool) {
	arrival, ok := attrs.Get(arrivalTimeKey).(*time.Time)
	if !ok || arrival == nil {
		return time.Time{}, false
	}

	return *arrival, true
}

const arrivalTimesBlockSize = 256

// arrivalTimes hands out slots from blocks, so stamping a packet does not
// allocate. Slots are never reused, as queued packets may still point to them.
type arrivalTimes struct {
	block []time.Time
}

func (a *arrivalTimes) next(arrival time.Time) *time.Time {
	if len(a.block) == 0 {
		a.block = make([]time.Time, arrivalTimesBlockSize)
	}
	slot := &a.block[0]
	*slot = arrival
	a.block = a.block[1:]

	return slot
}
