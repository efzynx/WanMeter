// Package collector polls the UPnP counter and turns counter observations into
// non-negative deltas, opening balance, reset and wrap transitions.
package collector

import (
	"fmt"
	"math"
	"time"

	"wanmeter/internal/storage"
)

// Reading is a pair of raw router WAN counters in bytes.
type Reading struct {
	Received int64
	Sent     int64
}

// ComputeSample calculates the next persistent state and deltas from the
// previous state and a fresh counter reading. It is pure and deterministic.
func ComputeSample(prev storage.State, sample Reading, now time.Time, loc *time.Location) (storage.SampleUpdate, error) {
	if sample.Received < 0 || sample.Sent < 0 {
		return storage.SampleUpdate{}, fmt.Errorf("negative counter reading")
	}
	if loc == nil {
		loc = time.UTC
	}
	local := now.In(loc)
	upd := storage.SampleUpdate{
		Time: now,
		Date: local.Format("2006-01-02"),
		Hour: local.Hour(),
	}
	next := prev
	next.LastSampleAt = &now
	next.LastSuccessAt = &now

	// Keep the polling interval measured from the previous successful sample.
	if prev.LastSampleAt != nil {
		if d := now.Sub(*prev.LastSampleAt); d > 0 {
			next.LastIntervalMS = d.Milliseconds()
		}
	} else {
		next.LastIntervalMS = 0
	}

	if prev.LastError != "" {
		upd.Events = append(upd.Events, storage.Event{
			Type:    "recovery",
			Message: "collector recovered: router counter is readable again",
		})
		next.LastError = ""
		next.LastErrorAt = nil
		next.ConsecutiveErrors = 0
	}

	if !prev.HasData() {
		// First sample becomes the opening balance: the router's counter already
		// contains real usage since its last reset, so total starts from it.
		next.OpeningRecordedAt = &now
		next.OpeningReceived = sample.Received
		next.OpeningSent = sample.Sent
		next.FirstRecordedAt = &now
		next.LastReceived = sample.Received
		next.LastSent = sample.Sent
		next.LastDeltaReceived = 0
		next.LastDeltaSent = 0
		upd.Events = append(upd.Events, storage.Event{
			Type:    "opening",
			Message: "initial router counter recorded as opening balance",
		})
		upd.Next = next
		return upd, nil
	}

	// Download direction.
	if sample.Received >= prev.LastReceived {
		next.LastReceived = sample.Received
		upd.DeltaReceived = sample.Received - prev.LastReceived
	} else if isWrap32(prev.LastReceived, sample.Received) {
		wrapDelta := (int64(math.MaxUint32) - prev.LastReceived) + 1 + sample.Received
		const full32 = int64(1) << 32
		if next.AccumulatedReceived > math.MaxInt64-full32 {
			return storage.SampleUpdate{}, fmt.Errorf("download accumulation overflow")
		}
		next.AccumulatedReceived += full32
		next.LastReceived = sample.Received
		next.WrapCount++
		upd.DeltaReceived = wrapDelta
		upd.Events = append(upd.Events, storage.Event{
			Type:          "wrap",
			Direction:     "download",
			Message:       fmt.Sprintf("download counter wrapped 32-bit from %d to %d", prev.LastReceived, sample.Received),
			PreviousValue: prev.LastReceived,
			NewValue:      sample.Received,
			Delta:         wrapDelta,
		})
	} else {
		// Router reboot or PPPoE reconnect reset the counter. Preserve the last
		// known counter in accumulated baseline before using the new epoch.
		if next.AccumulatedReceived > math.MaxInt64-prev.LastReceived {
			return storage.SampleUpdate{}, fmt.Errorf("download accumulation overflow")
		}
		next.AccumulatedReceived += prev.LastReceived
		next.LastReceived = sample.Received
		next.ResetCount++
		upd.DeltaReceived = sample.Received
		upd.Events = append(upd.Events, storage.Event{
			Type:          "reset",
			Direction:     "download",
			Message:       fmt.Sprintf("download counter reset from %d to %d; previous counter moved to accumulated baseline", prev.LastReceived, sample.Received),
			PreviousValue: prev.LastReceived,
			NewValue:      sample.Received,
			Delta:         sample.Received,
		})
	}

	// Upload direction, handled independently.
	if sample.Sent >= prev.LastSent {
		next.LastSent = sample.Sent
		upd.DeltaSent = sample.Sent - prev.LastSent
	} else if isWrap32(prev.LastSent, sample.Sent) {
		wrapDelta := (int64(math.MaxUint32) - prev.LastSent) + 1 + sample.Sent
		const full32 = int64(1) << 32
		if next.AccumulatedSent > math.MaxInt64-full32 {
			return storage.SampleUpdate{}, fmt.Errorf("upload accumulation overflow")
		}
		next.AccumulatedSent += full32
		next.LastSent = sample.Sent
		next.WrapCount++
		upd.DeltaSent = wrapDelta
		upd.Events = append(upd.Events, storage.Event{
			Type:          "wrap",
			Direction:     "upload",
			Message:       fmt.Sprintf("upload counter wrapped 32-bit from %d to %d", prev.LastSent, sample.Sent),
			PreviousValue: prev.LastSent,
			NewValue:      sample.Sent,
			Delta:         wrapDelta,
		})
	} else {
		if next.AccumulatedSent > math.MaxInt64-prev.LastSent {
			return storage.SampleUpdate{}, fmt.Errorf("upload accumulation overflow")
		}
		next.AccumulatedSent += prev.LastSent
		next.LastSent = sample.Sent
		next.ResetCount++
		upd.DeltaSent = sample.Sent
		upd.Events = append(upd.Events, storage.Event{
			Type:          "reset",
			Direction:     "upload",
			Message:       fmt.Sprintf("upload counter reset from %d to %d; previous counter moved to accumulated baseline", prev.LastSent, sample.Sent),
			PreviousValue: prev.LastSent,
			NewValue:      sample.Sent,
			Delta:         sample.Sent,
		})
	}

	next.LastDeltaReceived = upd.DeltaReceived
	next.LastDeltaSent = upd.DeltaSent
	upd.Next = next
	return upd, nil
}

// isWrap32 detects a plausible 32-bit counter wrap rather than a reset.
// A wrap can only happen when the previous value was in the last ~0.8% of
// uint32 and the wrapped delta is smaller than the previous value. Drops from
// typical multi-gigabyte values are treated as resets because router reboots
// and PPPoE reconnects commonly reset the counter there.
func isWrap32(prev, current int64) bool {
	const (
		max32     = int64(math.MaxUint32)
		topWindow = int64(0xFE000000)
	)
	if prev < 0 || current < 0 || current >= prev {
		return false
	}
	if prev > max32 || prev < topWindow {
		return false
	}
	wrapDelta := (max32 - prev) + 1 + current
	return wrapDelta > 0 && wrapDelta < prev
}
