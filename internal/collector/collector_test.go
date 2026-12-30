package collector

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"wanmeter/internal/storage"
	"wanmeter/internal/upnp"
)

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestCollectorPollErrorAndRecovery(t *testing.T) {
	dir := t.TempDir()
	store, err := storage.Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	loc := locJakarta(t)
	now := time.Date(2026, 12, 30, 9, 0, 0, 0, loc)
	calls := 0
	reader := readerFunc(func(ctx context.Context) (upnp.Counter, error) {
		calls++
		if calls == 1 {
			return upnp.Counter{}, errors.New("router unreachable")
		}
		return upnp.Counter{Received: 1_000_000, Sent: 200_000}, nil
	})
	coll := New(store, reader, 60*time.Second, loc, testLogger())
	coll.SetClock(func() time.Time { return now })
	ctx := context.Background()
	if err := coll.PollOnce(ctx); err == nil {
		t.Fatal("expected first poll error")
	}
	st, err := store.State(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if st.LastError != "router unreachable" || st.ConsecutiveErrors != 1 {
		t.Fatalf("error not persisted: %+v", st)
	}
	if st.HasData() {
		t.Fatal("no data should be recorded on failed poll")
	}
	now = now.Add(time.Minute)
	if err := coll.PollOnce(ctx); err != nil {
		t.Fatal(err)
	}
	st, err = store.State(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if st.LastError != "" || st.ConsecutiveErrors != 0 {
		t.Fatalf("error not cleared: %+v", st)
	}
	if st.Total() != 1_200_000 {
		t.Fatalf("unexpected total %d", st.Total())
	}
	events, err := store.RecentEvents(ctx, 10)
	if err != nil {
		t.Fatal(err)
	}
	types := map[string]bool{}
	for _, ev := range events {
		types[ev.Type] = true
	}
	if !types["error"] || !types["recovery"] || !types["opening"] {
		t.Fatalf("missing expected events: %+v", types)
	}
}

type readerFunc func(context.Context) (upnp.Counter, error)

func (f readerFunc) ReadCounters(ctx context.Context) (upnp.Counter, error) { return f(ctx) }

func TestCollectorDynamicInterval(t *testing.T) {
	dir := t.TempDir()
	store, err := storage.Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	loc := locJakarta(t)
	var calls int64
	r := readerFunc(func(ctx context.Context) (upnp.Counter, error) {
		n := atomic.AddInt64(&calls, 1)
		return upnp.Counter{Received: n * 100, Sent: n * 10}, nil
	})
	coll := New(store, r, 60*time.Second, loc, testLogger())
	if coll.Interval() != 60*time.Second {
		t.Fatalf("initial interval = %s", coll.Interval())
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		coll.Run(ctx)
		close(done)
	}()
	deadline := time.Now().Add(2 * time.Second)
	for atomic.LoadInt64(&calls) < 1 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	coll.SetInterval(30 * time.Millisecond)
	if coll.Interval() != 30*time.Millisecond {
		t.Fatalf("updated interval = %s", coll.Interval())
	}
	for atomic.LoadInt64(&calls) < 2 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("collector did not stop")
	}
	if atomic.LoadInt64(&calls) < 2 {
		t.Fatalf("expected a poll after interval change, calls=%d", atomic.LoadInt64(&calls))
	}
}

func TestCollectorRunStopsOnCancel(t *testing.T) {
	dir := t.TempDir()
	store, err := storage.Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	loc := locJakarta(t)
	r := readerFunc(func(ctx context.Context) (upnp.Counter, error) {
		return upnp.Counter{Received: 100, Sent: 50}, nil
	})
	coll := New(store, r, 10*time.Second, loc, testLogger())
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		coll.Run(ctx)
		close(done)
	}()
	// Wait briefly for immediate poll, then cancel.
	time.Sleep(100 * time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("collector did not stop after cancel")
	}
	st, err := store.State(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !st.HasData() || st.Total() != 150 {
		t.Fatalf("immediate poll not recorded: %+v", st)
	}
}
