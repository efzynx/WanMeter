package collector

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"wanmeter/internal/storage"
	"wanmeter/internal/upnp"
)

// Reader is the read-only UPnP counter source used by the collector.
type Reader interface {
	ReadCounters(ctx context.Context) (upnp.Counter, error)
}

// Collector polls the router counter on a fixed interval and persists samples.
type Collector struct {
	store    *storage.Store
	reader   Reader
	interval time.Duration
	loc      *time.Location
	logger   *slog.Logger
	now      func() time.Time
}

// New creates a Collector.
func New(store *storage.Store, reader Reader, interval time.Duration, loc *time.Location, logger *slog.Logger) *Collector {
	if loc == nil {
		loc = time.UTC
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &Collector{
		store:    store,
		reader:   reader,
		interval: interval,
		loc:      loc,
		logger:   logger,
		now:      time.Now,
	}
}

// SetClock overrides the clock, intended for tests.
func (c *Collector) SetClock(fn func() time.Time) {
	if fn != nil {
		c.now = fn
	}
}

// Run polls immediately and then on every interval until ctx is canceled.
// Poll errors are recorded and logged; they never stop the loop.
func (c *Collector) Run(ctx context.Context) {
	c.logger.Info("collector started", "interval", c.interval.String())
	// First poll immediately so a fresh database shows real usage quickly.
	c.safePoll(ctx)
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			c.logger.Info("collector stopped")
			return
		case <-ticker.C:
			c.safePoll(ctx)
		}
	}
}

func (c *Collector) safePoll(ctx context.Context) {
	if ctx.Err() != nil {
		return
	}
	pollCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if err := c.PollOnce(pollCtx); err != nil && !errors.Is(err, context.Canceled) && ctx.Err() == nil {
		c.logger.Warn("collector poll failed", "error", err.Error())
	}
}

// PollOnce performs one read and persists either the sample or the error.
func (c *Collector) PollOnce(ctx context.Context) error {
	now := c.now()
	counters, err := c.reader.ReadCounters(ctx)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		// Use a short independent context to record the error even if the poll
		// attempt timed out.
		recCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if recErr := c.store.RecordError(recCtx, now, err.Error()); recErr != nil {
			return errors.Join(err, recErr)
		}
		return err
	}
	reading := Reading{Received: counters.Received, Sent: counters.Sent}
	upd, err := c.store.ApplySample(ctx, func(prev storage.State) (storage.SampleUpdate, error) {
		return ComputeSample(prev, reading, now, c.loc)
	})
	if err != nil {
		recCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = c.store.RecordError(recCtx, now, "sample processing failed: "+err.Error())
		return err
	}
	for _, ev := range upd.Events {
		switch ev.Type {
		case "reset", "wrap":
			c.logger.Info("collector event", "type", ev.Type, "direction", ev.Direction, "message", ev.Message)
		case "recovery":
			c.logger.Info("collector recovered")
		case "opening":
			c.logger.Info("opening balance recorded", "received", upd.Next.OpeningReceived, "sent", upd.Next.OpeningSent)
		}
	}
	c.logger.Debug("sample stored", "received", reading.Received, "sent", reading.Sent, "delta_received", upd.DeltaReceived, "delta_sent", upd.DeltaSent, "date", upd.Date)
	return nil
}
