package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"wanmeter/internal/collector"
	"wanmeter/internal/config"
	"wanmeter/internal/httpapi"
	"wanmeter/internal/storage"
	"wanmeter/internal/upnp"
	"wanmeter/internal/usage"
)

var version = "dev"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "wanmeter:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load(os.Args[1:], nil)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			printUsage()
			return nil
		}
		return err
	}
	if cfg.ShowVersion {
		fmt.Println("wanmeter", version)
		return nil
	}
	logger, err := newLogger(cfg.LogLevel)
	if err != nil {
		return err
	}
	slog.SetDefault(logger)
	if cfg.ConfigFile != "" {
		logger.Info("config file loaded", "path", cfg.ConfigFile)
	}
	for _, w := range cfg.Warnings {
		logger.Warn("security warning", "detail", w)
	}

	store, err := storage.Open(cfg.DBPath)
	if err != nil {
		return fmt.Errorf("open storage: %w", err)
	}
	defer store.Close()

	// A poll interval selected from the dashboard is persisted in settings and
	// overrides the startup config default.
	if settings, err := store.Settings(context.Background()); err == nil && settings.PollIntervalSeconds >= 10 {
		cfg.PollInterval = time.Duration(settings.PollIntervalSeconds) * time.Second
		logger.Info("using persisted collector interval", "interval", cfg.PollInterval.String())
	}

	upnpClient, err := upnp.NewClient(upnp.Options{
		SSDPTimeout:    cfg.SSDPTimeout,
		HTTPTimeout:    cfg.HTTPTimeout,
		DescriptionURL: cfg.DescriptionURL,
		ControlURL:     cfg.ControlURL,
	})
	if err != nil {
		return fmt.Errorf("init upnp client: %w", err)
	}
	coll := collector.New(store, upnpClient, cfg.PollInterval, cfg.Location, logger)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		coll.Run(ctx)
	}()
	wg.Add(1)
	go func() {
		defer wg.Done()
		runRetention(ctx, store, cfg, logger)
	}()

	api := httpapi.New(cfg, store, logger, version)
	api.SetPollIntervalProvider(coll.Interval)
	api.SetPollIntervalUpdater(func(d time.Duration) {
		coll.SetInterval(d)
		logger.Info("collector poll interval changed", "interval", d.String())
	})
	srv := &http.Server{
		Addr:              cfg.Bind,
		Handler:           api.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      20 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    64 << 10,
	}

	serverErr := make(chan error, 1)
	go func() {
		logger.Info("wanmeter listening",
			"addr", cfg.Bind,
			"db", cfg.DBPath,
			"timezone", cfg.Timezone,
			"poll_interval", cfg.PollInterval.String(),
			"auth_enabled", cfg.AuthEnabled(),
			"version", version,
		)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
		close(serverErr)
	}()

	select {
	case <-ctx.Done():
		logger.Info("shutdown signal received")
	case err := <-serverErr:
		if err != nil {
			stop()
			wg.Wait()
			return fmt.Errorf("http server: %w", err)
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("http shutdown error", "error", err.Error())
	}
	stop()
	wg.Wait()
	logger.Info("wanmeter stopped")
	return nil
}

func printUsage() {
	fmt.Print(`Usage: wanmeter [flags]

WanMeter records home internet usage from the router UPnP WAN counters.

Flags:
  -bind string                 HTTP listen address (default 0.0.0.0:8091)
  -db string                   SQLite database path (default /var/lib/wanmeter/wanmeter.db)
  -timezone string             IANA timezone (default Asia/Jakarta)
  -poll-interval duration      UPnP poll interval, minimum 10s (default 60s)
  -ssdp-timeout duration       SSDP discovery timeout (default 3s)
  -http-timeout duration       UPnP HTTP timeout (default 5s)
  -upnp-description-url string fallback UPnP device description URL
  -upnp-control-url string     fallback UPnP control URL
  -auth-token string           optional API token (prefer environment variable)
  -auth-basic-user string      optional Basic Auth username
  -auth-basic-pass string      optional Basic Auth password (prefer environment variable)
  -log-level string            debug, info, warn, error (default info)
  -retention-days int          hourly/event retention in days (default 90)
  -config string               KEY=VALUE config file path
  -version                     print version and exit

Priority: flags > environment (WANMETER_*) > config file > defaults.
Do not commit real tokens or passwords to configuration files.
`)
}

func newLogger(level string) (*slog.Logger, error) {
	var lvl slog.Level
	switch strings.ToLower(level) {
	case "debug":
		lvl = slog.LevelDebug
	case "", "info":
		lvl = slog.LevelInfo
	case "warn":
		lvl = slog.LevelWarn
	case "error":
		lvl = slog.LevelError
	default:
		return nil, fmt.Errorf("invalid log level %q", level)
	}
	h := slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: lvl})
	return slog.New(h), nil
}

func runRetention(ctx context.Context, store *storage.Store, cfg config.Config, logger *slog.Logger) {
	prune := func() {
		pctx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		now := time.Now()
		olderDate := now.In(cfg.Location).AddDate(0, 0, -cfg.RetentionDays).Format(usage.DateLayout)
		olderThan := now.Add(-time.Duration(cfg.RetentionDays) * 24 * time.Hour)
		hourly, events, err := store.Prune(pctx, olderDate, olderThan)
		if err != nil {
			if ctx.Err() == nil {
				logger.Warn("retention prune failed", "error", err.Error())
			}
			return
		}
		if hourly > 0 || events > 0 {
			logger.Info("retention prune completed", "hourly_deleted", hourly, "events_deleted", events)
		}
	}
	prune()
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			prune()
		}
	}
}
