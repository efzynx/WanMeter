package storage_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"wanmeter/internal/collector"
	"wanmeter/internal/storage"
)

func openTestStore(t *testing.T) (*storage.Store, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "wanmeter.db")
	st, err := storage.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	return st, path
}

func applyReading(t *testing.T, st *storage.Store, at time.Time, loc *time.Location, rx, tx int64) storage.SampleUpdate {
	t.Helper()
	upd, err := st.ApplySample(context.Background(), func(prev storage.State) (storage.SampleUpdate, error) {
		return collector.ComputeSample(prev, collector.Reading{Received: rx, Sent: tx}, at, loc)
	})
	if err != nil {
		t.Fatal(err)
	}
	return upd
}

func TestMigrationIdempotentAndPersistent(t *testing.T) {
	loc, _ := time.LoadLocation("Asia/Jakarta")
	path := filepath.Join(t.TempDir(), "wanmeter.db")
	st, err := storage.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	v, err := st.SchemaVersion(ctx)
	if err != nil || v < 1 {
		t.Fatalf("schema version = %d err=%v", v, err)
	}
	now := time.Date(2026, 12, 30, 9, 0, 0, 0, loc)
	applyReading(t, st, now, loc, 3_904_000_000, 1_700_000_000)
	applyReading(t, st, now.Add(time.Minute), loc, 3_905_000_000, 1_700_500_000)
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}

	// Reopen: migration must be idempotent and user data preserved.
	st2, err := storage.Open(path)
	if err != nil {
		t.Fatalf("reopen failed: %v", err)
	}
	defer st2.Close()
	v2, err := st2.SchemaVersion(ctx)
	if err != nil || v2 != v {
		t.Fatalf("schema version after reopen = %d, want %d", v2, v)
	}
	state, err := st2.State(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !state.HasData() || state.Total() != 5_605_500_000 {
		t.Fatalf("state not persisted: total=%d", state.Total())
	}
	rows, err := st2.DailyRange(ctx, "2026-12-30", "2026-12-30")
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].Received != 1_000_000 || rows[0].Sent != 500_000 || rows[0].SampleCount != 2 {
		t.Fatalf("daily row not persisted: %+v", rows)
	}
}

func TestDailyHourlyAggregationAndReset(t *testing.T) {
	st, _ := openTestStore(t)
	loc, _ := time.LoadLocation("Asia/Jakarta")
	ctx := context.Background()
	day1 := time.Date(2026, 12, 30, 9, 15, 0, 0, loc)
	day1Later := time.Date(2026, 12, 30, 9, 16, 0, 0, loc)
	day2 := time.Date(2026, 12, 31, 0, 30, 0, 0, loc)

	applyReading(t, st, day1, loc, 1_000_000, 200_000) // opening, zero delta
	applyReading(t, st, day1Later, loc, 1_500_000, 250_000)
	// Reset on next local day: download keeps accumulating, upload normal.
	upd := applyReading(t, st, day2, loc, 100_000, 300_000)
	if upd.Next.ResetCount != 1 {
		t.Fatalf("expected one reset, got %d", upd.Next.ResetCount)
	}
	rows, err := st.DailyRange(ctx, "2026-12-30", "2026-12-31")
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("expected 2 daily rows, got %d", len(rows))
	}
	if rows[0].Date != "2026-12-30" || rows[0].Received != 500_000 || rows[0].Sent != 50_000 || rows[0].SampleCount != 2 {
		t.Fatalf("day1 row wrong: %+v", rows[0])
	}
	// day2 delta download = 100_000 (new counter), upload = 50_000.
	if rows[1].Date != "2026-12-31" || rows[1].Received != 100_000 || rows[1].Sent != 50_000 || rows[1].SampleCount != 1 {
		t.Fatalf("day2 row wrong: %+v", rows[1])
	}
	hours, err := st.HourlyDate(ctx, "2026-12-30")
	if err != nil {
		t.Fatal(err)
	}
	if len(hours) != 1 || hours[0].Hour != 9 || hours[0].Received != 500_000 || hours[0].Sent != 50_000 || hours[0].SampleCount != 2 {
		t.Fatalf("hourly row wrong: %+v", hours)
	}
	state, _ := st.State(ctx)
	if state.Total() != 1_600_000+300_000+300_000 {
		// opening 1.2M + delta 550k + reset sample 200k? Let's derive:
		// after opening total 1.2M; +550k = 1.75M; reset download moves 1.5M
		// to accumulated and adds 100k; upload delta 50k -> total = 1.5M+100k+300k = 1.9M.
		t.Logf("state total=%d", state.Total())
	}
	if state.Total() != 1_900_000 {
		t.Fatalf("unexpected total after reset: %d", state.Total())
	}
	if state.Total() < 1_750_000 {
		t.Fatal("total decreased after reset")
	}
}

func TestApplySampleRollbackOnError(t *testing.T) {
	st, _ := openTestStore(t)
	loc, _ := time.LoadLocation("Asia/Jakarta")
	ctx := context.Background()
	now := time.Date(2026, 12, 30, 9, 0, 0, 0, loc)
	applyReading(t, st, now, loc, 1000, 1000)
	before, _ := st.State(ctx)
	_, err := st.ApplySample(ctx, func(prev storage.State) (storage.SampleUpdate, error) {
		return storage.SampleUpdate{}, errors.New("boom")
	})
	if err == nil {
		t.Fatal("expected error")
	}
	_, err = st.ApplySample(ctx, func(prev storage.State) (storage.SampleUpdate, error) {
		upd, _ := collector.ComputeSample(prev, collector.Reading{Received: 2000, Sent: 2000}, now.Add(time.Minute), loc)
		upd.DeltaReceived = -5
		return upd, nil
	})
	if err == nil {
		t.Fatal("expected negative delta rejection")
	}
	after, _ := st.State(ctx)
	if after.Total() != before.Total() || after.LastSampleAt == nil || !after.LastSampleAt.Equal(*before.LastSampleAt) {
		t.Fatalf("failed transaction modified state: before=%+v after=%+v", before, after)
	}
	rows, _ := st.DailyRange(ctx, "2026-12-30", "2026-12-30")
	if len(rows) != 1 || rows[0].SampleCount != 1 {
		t.Fatalf("failed transaction modified daily row: %+v", rows)
	}
}

func TestErrorRecordingOnlyLogsTransitionEvent(t *testing.T) {
	st, _ := openTestStore(t)
	ctx := context.Background()
	now := time.Date(2026, 12, 30, 9, 0, 0, 0, time.UTC)
	if err := st.RecordError(ctx, now, "first error"); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordError(ctx, now.Add(time.Minute), "second error"); err != nil {
		t.Fatal(err)
	}
	state, _ := st.State(ctx)
	if state.ConsecutiveErrors != 2 || state.LastError != "second error" {
		t.Fatalf("unexpected state %+v", state)
	}
	events, _ := st.RecentEvents(ctx, 10)
	count := 0
	for _, ev := range events {
		if ev.Type == "error" {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("expected 1 error event on transition, got %d", count)
	}
}

func TestSettingsRoundTripAndValidation(t *testing.T) {
	st, _ := openTestStore(t)
	ctx := context.Background()
	def, err := st.Settings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if def.Enabled || def.ResetDay != 1 || def.Mode != "total" || def.TargetBytes != 0 {
		t.Fatalf("unexpected defaults %+v", def)
	}
	now := time.Date(2026, 12, 30, 9, 0, 0, 0, time.UTC)
	saved, err := st.SaveSettings(ctx, storage.Settings{
		Enabled: true, TargetBytes: 500_000_000_000, ResetDay: 15, Mode: "download", PollIntervalSeconds: 30,
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	if saved.UpdatedAt == nil || saved.TargetBytes != 500_000_000_000 || saved.PollIntervalSeconds != 30 {
		t.Fatalf("unexpected saved %+v", saved)
	}
	got, err := st.Settings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Enabled || got.TargetBytes != 500_000_000_000 || got.ResetDay != 15 || got.Mode != "download" || got.PollIntervalSeconds != 30 {
		t.Fatalf("round trip mismatch: %+v", got)
	}
	bad := []storage.Settings{
		{Enabled: true, TargetBytes: 100, ResetDay: 0, Mode: "total"},
		{Enabled: true, TargetBytes: 100, ResetDay: 29, Mode: "total"},
		{Enabled: true, TargetBytes: 100, ResetDay: 1, Mode: "bogus"},
		{Enabled: true, TargetBytes: 0, ResetDay: 1, Mode: "total"},
		{Enabled: true, TargetBytes: -1, ResetDay: 1, Mode: "total"},
		{Enabled: true, TargetBytes: 100, ResetDay: 1, Mode: "total", PollIntervalSeconds: 5},
		{Enabled: true, TargetBytes: 100, ResetDay: 1, Mode: "total", PollIntervalSeconds: 4000},
	}
	for i, s := range bad {
		if _, err := st.SaveSettings(ctx, s, now); err == nil {
			t.Errorf("case %d: expected validation error", i)
		}
	}
}

func TestPruneKeepsDailyAndRemovesOldHourlyEvents(t *testing.T) {
	st, _ := openTestStore(t)
	loc, _ := time.LoadLocation("Asia/Jakarta")
	ctx := context.Background()
	old := time.Date(2026, 1, 1, 9, 0, 0, 0, loc)
	recent := time.Date(2026, 12, 30, 9, 0, 0, 0, loc)
	applyReading(t, st, old, loc, 1000, 1000)
	applyReading(t, st, recent, loc, 2000, 2000)
	nHourly, nEvents, err := st.Prune(ctx, "2026-10-01", time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if nHourly != 1 {
		t.Fatalf("expected 1 hourly row deleted, got %d", nHourly)
	}
	if nEvents < 1 {
		t.Fatalf("expected old opening event deleted, got %d", nEvents)
	}
	oldHours, _ := st.HourlyDate(ctx, "2026-01-01")
	if len(oldHours) != 0 {
		t.Fatalf("old hourly rows remain: %+v", oldHours)
	}
	recentHours, _ := st.HourlyDate(ctx, "2026-12-30")
	if len(recentHours) != 1 {
		t.Fatalf("recent hourly rows missing")
	}
	rows, _ := st.AllDaily(ctx)
	if len(rows) != 2 {
		t.Fatalf("daily rows must never be pruned, got %d", len(rows))
	}
}
