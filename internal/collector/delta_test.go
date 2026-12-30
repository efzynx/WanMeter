package collector

import (
	"testing"
	"time"

	"wanmeter/internal/storage"
)

func locJakarta(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

func firstSample(t *testing.T, loc *time.Location, rx, tx int64, at time.Time) storage.SampleUpdate {
	t.Helper()
	upd, err := ComputeSample(storage.State{}, Reading{Received: rx, Sent: tx}, at, loc)
	if err != nil {
		t.Fatal(err)
	}
	return upd
}

func TestOpeningBalanceFirstSample(t *testing.T) {
	loc := locJakarta(t)
	now := time.Date(2026, 12, 30, 9, 0, 0, 0, loc)
	upd := firstSample(t, loc, 3_904_000_000, 1_700_000_000, now)
	st := upd.Next
	if !st.HasData() {
		t.Fatal("expected HasData after first sample")
	}
	if st.OpeningReceived != 3_904_000_000 || st.OpeningSent != 1_700_000_000 {
		t.Fatalf("unexpected opening: %d/%d", st.OpeningReceived, st.OpeningSent)
	}
	if st.TotalReceived() != 3_904_000_000 || st.TotalSent() != 1_700_000_000 || st.Total() != 5_604_000_000 {
		t.Fatalf("opening must immediately accumulate: got %d/%d total=%d", st.TotalReceived(), st.TotalSent(), st.Total())
	}
	if upd.DeltaReceived != 0 || upd.DeltaSent != 0 {
		t.Fatalf("opening sample must not create a daily delta, got %d/%d", upd.DeltaReceived, upd.DeltaSent)
	}
	if upd.Date != "2026-12-30" || upd.Hour != 9 {
		t.Fatalf("unexpected bucket %s %d", upd.Date, upd.Hour)
	}
	if st.OpeningRecordedAt == nil || !st.OpeningRecordedAt.Equal(now) || st.FirstRecordedAt == nil || !st.FirstRecordedAt.Equal(now) {
		t.Fatal("opening/first timestamps not set")
	}
	if len(upd.Events) != 1 || upd.Events[0].Type != "opening" {
		t.Fatalf("expected opening event, got %+v", upd.Events)
	}
}

func TestNormalDelta(t *testing.T) {
	loc := locJakarta(t)
	t0 := time.Date(2026, 12, 30, 9, 0, 0, 0, loc)
	t1 := t0.Add(60 * time.Second)
	prev := firstSample(t, loc, 1_000_000, 500_000, t0).Next
	upd, err := ComputeSample(prev, Reading{Received: 1_500_000, Sent: 700_000}, t1, loc)
	if err != nil {
		t.Fatal(err)
	}
	if upd.DeltaReceived != 500_000 || upd.DeltaSent != 200_000 {
		t.Fatalf("unexpected delta %d/%d", upd.DeltaReceived, upd.DeltaSent)
	}
	if upd.Next.TotalReceived() != 1_500_000 || upd.Next.TotalSent() != 700_000 {
		t.Fatalf("unexpected total %d/%d", upd.Next.TotalReceived(), upd.Next.TotalSent())
	}
	if upd.Next.LastIntervalMS != 60_000 {
		t.Fatalf("expected 60000ms interval, got %d", upd.Next.LastIntervalMS)
	}
	if upd.Next.ResetCount != 0 || upd.Next.WrapCount != 0 {
		t.Fatalf("unexpected reset/wrap counts")
	}
}

func TestZeroDeltaSameCounter(t *testing.T) {
	loc := locJakarta(t)
	t0 := time.Date(2026, 12, 30, 9, 0, 0, 0, loc)
	prev := firstSample(t, loc, 100, 200, t0).Next
	upd, err := ComputeSample(prev, Reading{Received: 100, Sent: 200}, t0.Add(time.Minute), loc)
	if err != nil {
		t.Fatal(err)
	}
	if upd.DeltaReceived != 0 || upd.DeltaSent != 0 {
		t.Fatalf("expected zero delta")
	}
	if upd.Next.Total() != prev.Total() {
		t.Fatalf("total changed on equal counters")
	}
}

func TestResetPreservesAccumulation(t *testing.T) {
	loc := locJakarta(t)
	t0 := time.Date(2026, 12, 30, 9, 0, 0, 0, loc)
	prev := firstSample(t, loc, 3_904_000_000, 1_700_000_000, t0).Next
	// Normal delta before reboot.
	prevUpd, err := ComputeSample(prev, Reading{Received: 4_000_000_000, Sent: 1_750_000_000}, t0.Add(time.Minute), loc)
	if err != nil {
		t.Fatal(err)
	}
	before := prevUpd.Next
	beforeTotal := before.Total()
	// Router reboot: both counters reset to 10 MB / 2 MB.
	after, err := ComputeSample(before, Reading{Received: 10_000_000, Sent: 2_000_000}, t0.Add(2*time.Minute), loc)
	if err != nil {
		t.Fatal(err)
	}
	st := after.Next
	if st.AccumulatedReceived != 4_000_000_000 || st.AccumulatedSent != 1_750_000_000 {
		t.Fatalf("previous counters not moved to accumulated: %d/%d", st.AccumulatedReceived, st.AccumulatedSent)
	}
	if st.LastReceived != 10_000_000 || st.LastSent != 2_000_000 {
		t.Fatalf("new counters not stored: %d/%d", st.LastReceived, st.LastSent)
	}
	wantTotal := beforeTotal + 12_000_000
	if st.Total() != wantTotal {
		t.Fatalf("total after reset = %d, want %d", st.Total(), wantTotal)
	}
	if st.Total() < beforeTotal {
		t.Fatal("historical total decreased after reset")
	}
	if after.DeltaReceived != 10_000_000 || after.DeltaSent != 2_000_000 {
		t.Fatalf("reset sample delta should be new counter values: %d/%d", after.DeltaReceived, after.DeltaSent)
	}
	if st.ResetCount != 2 {
		t.Fatalf("expected 2 reset events for both directions, got %d", st.ResetCount)
	}
	resets := 0
	for _, ev := range after.Events {
		if ev.Type == "reset" {
			resets++
		}
	}
	if resets != 2 {
		t.Fatalf("expected two reset events, got %d", resets)
	}
}

func TestResetOneDirectionOnly(t *testing.T) {
	loc := locJakarta(t)
	t0 := time.Date(2026, 12, 30, 9, 0, 0, 0, loc)
	prev := firstSample(t, loc, 500_000_000, 100_000_000, t0).Next
	upd, err := ComputeSample(prev, Reading{Received: 5_000_000, Sent: 100_050_000}, t0.Add(time.Minute), loc)
	if err != nil {
		t.Fatal(err)
	}
	st := upd.Next
	if st.ResetCount != 1 {
		t.Fatalf("expected 1 reset, got %d", st.ResetCount)
	}
	if st.AccumulatedReceived != 500_000_000 || st.AccumulatedSent != 0 {
		t.Fatalf("only download should move to accumulated: %d/%d", st.AccumulatedReceived, st.AccumulatedSent)
	}
	if upd.DeltaReceived != 5_000_000 || upd.DeltaSent != 50_000 {
		t.Fatalf("unexpected deltas %d/%d", upd.DeltaReceived, upd.DeltaSent)
	}
	if st.Total() != 500_000_000+5_000_000+100_050_000 {
		t.Fatalf("unexpected total %d", st.Total())
	}
}

func TestWrap32Bit(t *testing.T) {
	loc := locJakarta(t)
	t0 := time.Date(2026, 12, 30, 9, 0, 0, 0, loc)
	max32 := int64(0xFFFFFFFF)
	prev := firstSample(t, loc, max32-255, 1000, t0).Next
	// Received wraps from max32-255 to 500: delta = 255 + 1 + 500 = 756.
	upd, err := ComputeSample(prev, Reading{Received: 500, Sent: 2000}, t0.Add(time.Minute), loc)
	if err != nil {
		t.Fatal(err)
	}
	st := upd.Next
	if upd.DeltaReceived != 756 {
		t.Fatalf("wrap delta = %d, want 756", upd.DeltaReceived)
	}
	if upd.DeltaSent != 1000 {
		t.Fatalf("sent delta = %d, want 1000", upd.DeltaSent)
	}
	if st.WrapCount != 1 || st.ResetCount != 0 {
		t.Fatalf("expected 1 wrap and 0 reset, got %d/%d", st.WrapCount, st.ResetCount)
	}
	if st.AccumulatedReceived != int64(1)<<32 {
		t.Fatalf("wrap should add one full 32-bit cycle to baseline, got %d", st.AccumulatedReceived)
	}
	if st.Total() != prev.Total()+1756 {
		t.Fatalf("unexpected total after wrap: %d vs %d", st.Total(), prev.Total()+1756)
	}
	foundWrap := false
	for _, ev := range upd.Events {
		if ev.Type == "wrap" && ev.Direction == "download" {
			foundWrap = true
		}
	}
	if !foundWrap {
		t.Fatal("missing wrap event")
	}
}

func TestWrapRequiresPlausibleTopRange(t *testing.T) {
	loc := locJakarta(t)
	t0 := time.Date(2026, 12, 30, 9, 0, 0, 0, loc)
	// A drop from 100 MB to 10 MB is a reset, not a 32-bit wrap.
	prev := firstSample(t, loc, 100_000_000, 100_000_000, t0).Next
	upd, err := ComputeSample(prev, Reading{Received: 10_000_000, Sent: 10_000_000}, t0.Add(time.Minute), loc)
	if err != nil {
		t.Fatal(err)
	}
	if upd.Next.WrapCount != 0 || upd.Next.ResetCount != 2 {
		t.Fatalf("expected reset not wrap, got wrap=%d reset=%d", upd.Next.WrapCount, upd.Next.ResetCount)
	}
}

func TestRecoveryEventClearsError(t *testing.T) {
	loc := locJakarta(t)
	t0 := time.Date(2026, 12, 30, 9, 0, 0, 0, loc)
	prev := firstSample(t, loc, 1000, 2000, t0).Next
	errAt := t0.Add(time.Minute)
	prev.LastError = "dial tcp timeout"
	prev.LastErrorAt = &errAt
	prev.ConsecutiveErrors = 3
	upd, err := ComputeSample(prev, Reading{Received: 1100, Sent: 2100}, t0.Add(2*time.Minute), loc)
	if err != nil {
		t.Fatal(err)
	}
	if upd.Next.LastError != "" || upd.Next.ConsecutiveErrors != 0 {
		t.Fatalf("error not cleared: %q/%d", upd.Next.LastError, upd.Next.ConsecutiveErrors)
	}
	found := false
	for _, ev := range upd.Events {
		if ev.Type == "recovery" {
			found = true
		}
	}
	if !found {
		t.Fatal("missing recovery event")
	}
}

func TestNegativeReadingRejected(t *testing.T) {
	loc := locJakarta(t)
	if _, err := ComputeSample(storage.State{}, Reading{Received: -1, Sent: 0}, time.Now(), loc); err == nil {
		t.Fatal("expected error for negative reading")
	}
}
