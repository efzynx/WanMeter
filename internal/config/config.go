// Package config loads WanMeter configuration from defaults, a simple
// KEY=VALUE file, environment variables, and command line flags.
//
// Priority, from lowest to highest: defaults, config file, environment
// variables, command line flags.
package config

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"
)

const (
	DefaultBind         = "0.0.0.0:8091"
	DefaultDBPath       = "/var/lib/wanmeter/wanmeter.db"
	DefaultTimezone     = "Asia/Jakarta"
	DefaultPollInterval = 60 * time.Second
	MinPollInterval     = 10 * time.Second
	DefaultSSDPTimeout  = 3 * time.Second
	DefaultHTTPTimeout  = 5 * time.Second
	DefaultRetentionDay = 90
	DefaultConfigPath   = "/etc/wanmeter/wanmeter.conf"
)

// Config contains the runtime configuration for WanMeter.
type Config struct {
	Bind           string
	DBPath         string
	Timezone       string
	PollInterval   time.Duration
	SSDPTimeout    time.Duration
	HTTPTimeout    time.Duration
	DescriptionURL string
	ControlURL     string
	AuthToken      string
	AuthBasicUser  string
	AuthBasicPass  string
	LogLevel       string
	RetentionDays  int
	ConfigFile     string
	ShowVersion    bool
	Warnings       []string
	Location       *time.Location
}

// Default returns the portable default configuration.
func Default() Config {
	return Config{
		Bind:          DefaultBind,
		DBPath:        DefaultDBPath,
		Timezone:      DefaultTimezone,
		PollInterval:  DefaultPollInterval,
		SSDPTimeout:   DefaultSSDPTimeout,
		HTTPTimeout:   DefaultHTTPTimeout,
		LogLevel:      "info",
		RetentionDays: DefaultRetentionDay,
	}
}

// Load parses configuration from args, environment and optional config file.
// getenv may be nil, in which case os.Getenv is used.
func Load(args []string, getenv func(string) string) (Config, error) {
	if getenv == nil {
		getenv = os.Getenv
	}
	cfg := Default()

	fs := flag.NewFlagSet("wanmeter", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var (
		flagBind       = fs.String("bind", cfg.Bind, "HTTP listen address")
		flagDB         = fs.String("db", cfg.DBPath, "SQLite database path")
		flagTimezone   = fs.String("timezone", cfg.Timezone, "IANA timezone")
		flagPoll       = fs.Duration("poll-interval", cfg.PollInterval, "UPnP poll interval")
		flagSSDP       = fs.Duration("ssdp-timeout", cfg.SSDPTimeout, "SSDP discovery timeout")
		flagHTTPTO     = fs.Duration("http-timeout", cfg.HTTPTimeout, "UPnP HTTP timeout")
		flagDescURL    = fs.String("upnp-description-url", cfg.DescriptionURL, "fallback UPnP description URL")
		flagControlURL = fs.String("upnp-control-url", cfg.ControlURL, "fallback UPnP control URL")
		flagAuthToken  = fs.String("auth-token", cfg.AuthToken, "optional API token (secret)")
		flagBasicUser  = fs.String("auth-basic-user", cfg.AuthBasicUser, "optional Basic Auth username")
		flagBasicPass  = fs.String("auth-basic-pass", cfg.AuthBasicPass, "optional Basic Auth password (secret)")
		flagLogLevel   = fs.String("log-level", cfg.LogLevel, "log level: debug, info, warn, error")
		flagRetention  = fs.Int("retention-days", cfg.RetentionDays, "retention for hourly buckets and events")
		flagConfigFile = fs.String("config", "", "path to KEY=VALUE config file")
		flagVersion    = fs.Bool("version", false, "print version and exit")
	)
	if err := fs.Parse(args); err != nil {
		return cfg, err
	}
	if fs.NArg() > 0 {
		return cfg, fmt.Errorf("unexpected arguments: %s", strings.Join(fs.Args(), " "))
	}
	setFlags := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { setFlags[f.Name] = true })

	configPath := ""
	if setFlags["config"] {
		configPath = *flagConfigFile
	} else if v := strings.TrimSpace(getenv("WANMETER_CONFIG")); v != "" {
		configPath = v
	} else if _, err := os.Stat(DefaultConfigPath); err == nil {
		configPath = DefaultConfigPath
	}
	cfg.ConfigFile = configPath

	fileVals, err := readConfigFile(configPath)
	if err != nil {
		return cfg, err
	}
	applyKV := func(key, value string) error {
		return setValue(&cfg, normalizeKey(key), value)
	}
	for _, kv := range fileVals {
		if err := applyKV(kv.key, kv.value); err != nil {
			return cfg, fmt.Errorf("%s: %w", kv.key, err)
		}
	}

	envKeys := []string{
		"WANMETER_BIND",
		"WANMETER_DB",
		"WANMETER_TIMEZONE",
		"WANMETER_POLL_INTERVAL",
		"WANMETER_SSDP_TIMEOUT",
		"WANMETER_HTTP_TIMEOUT",
		"WANMETER_UPNP_DESCRIPTION_URL",
		"WANMETER_UPNP_CONTROL_URL",
		"WANMETER_AUTH_TOKEN",
		"WANMETER_AUTH_BASIC_USER",
		"WANMETER_AUTH_BASIC_PASS",
		"WANMETER_LOG_LEVEL",
		"WANMETER_RETENTION_DAYS",
	}
	for _, key := range envKeys {
		if v := strings.TrimSpace(getenv(key)); v != "" {
			if err := applyKV(key, v); err != nil {
				return cfg, fmt.Errorf("%s: %w", key, err)
			}
		}
	}

	// Command line flags have highest priority.
	if setFlags["bind"] {
		cfg.Bind = *flagBind
	}
	if setFlags["db"] {
		cfg.DBPath = *flagDB
	}
	if setFlags["timezone"] {
		cfg.Timezone = *flagTimezone
	}
	if setFlags["poll-interval"] {
		cfg.PollInterval = *flagPoll
	}
	if setFlags["ssdp-timeout"] {
		cfg.SSDPTimeout = *flagSSDP
	}
	if setFlags["http-timeout"] {
		cfg.HTTPTimeout = *flagHTTPTO
	}
	if setFlags["upnp-description-url"] {
		cfg.DescriptionURL = *flagDescURL
	}
	if setFlags["upnp-control-url"] {
		cfg.ControlURL = *flagControlURL
	}
	if setFlags["auth-token"] {
		cfg.AuthToken = *flagAuthToken
	}
	if setFlags["auth-basic-user"] {
		cfg.AuthBasicUser = *flagBasicUser
	}
	if setFlags["auth-basic-pass"] {
		cfg.AuthBasicPass = *flagBasicPass
	}
	if setFlags["log-level"] {
		cfg.LogLevel = *flagLogLevel
	}
	if setFlags["retention-days"] {
		cfg.RetentionDays = *flagRetention
	}
	cfg.ShowVersion = *flagVersion

	if err := cfg.Validate(); err != nil {
		return cfg, err
	}
	return cfg, nil
}

func normalizeKey(key string) string {
	key = strings.TrimSpace(strings.ToUpper(key))
	key = strings.ReplaceAll(key, "-", "_")
	if !strings.HasPrefix(key, "WANMETER_") {
		key = "WANMETER_" + key
	}
	switch key {
	case "WANMETER_DATABASE":
		key = "WANMETER_DB"
	case "WANMETER_DESCRIPTION_URL":
		key = "WANMETER_UPNP_DESCRIPTION_URL"
	case "WANMETER_CONTROL_URL":
		key = "WANMETER_UPNP_CONTROL_URL"
	case "WANMETER_POLL_INTERVAL_SECONDS":
		key = "WANMETER_POLL_INTERVAL"
	}
	return key
}

func setValue(cfg *Config, key, value string) error {
	value = strings.TrimSpace(value)
	switch key {
	case "WANMETER_BIND":
		cfg.Bind = value
	case "WANMETER_DB":
		cfg.DBPath = value
	case "WANMETER_TIMEZONE":
		cfg.Timezone = value
	case "WANMETER_POLL_INTERVAL":
		d, err := parseDuration(value)
		if err != nil {
			return err
		}
		cfg.PollInterval = d
	case "WANMETER_SSDP_TIMEOUT":
		d, err := parseDuration(value)
		if err != nil {
			return err
		}
		cfg.SSDPTimeout = d
	case "WANMETER_HTTP_TIMEOUT":
		d, err := parseDuration(value)
		if err != nil {
			return err
		}
		cfg.HTTPTimeout = d
	case "WANMETER_UPNP_DESCRIPTION_URL":
		cfg.DescriptionURL = value
	case "WANMETER_UPNP_CONTROL_URL":
		cfg.ControlURL = value
	case "WANMETER_AUTH_TOKEN":
		cfg.AuthToken = value
	case "WANMETER_AUTH_BASIC_USER":
		cfg.AuthBasicUser = value
	case "WANMETER_AUTH_BASIC_PASS":
		cfg.AuthBasicPass = value
	case "WANMETER_LOG_LEVEL":
		cfg.LogLevel = strings.ToLower(value)
	case "WANMETER_RETENTION_DAYS":
		n, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("invalid integer")
		}
		cfg.RetentionDays = n
	default:
		return fmt.Errorf("unknown configuration key")
	}
	return nil
}

func parseDuration(value string) (time.Duration, error) {
	if n, err := strconv.Atoi(value); err == nil {
		return time.Duration(n) * time.Second, nil
	}
	return time.ParseDuration(value)
}

type kv struct{ key, value string }

func readConfigFile(path string) ([]kv, error) {
	if path == "" {
		return nil, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open config file: %w", err)
	}
	defer f.Close()
	var out []kv
	sc := bufio.NewScanner(f)
	lineNo := 0
	for sc.Scan() {
		lineNo++
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		eq := strings.IndexByte(line, '=')
		if eq < 0 {
			return nil, fmt.Errorf("%s:%d: expected KEY=VALUE", path, lineNo)
		}
		key := strings.TrimSpace(line[:eq])
		val := strings.TrimSpace(line[eq+1:])
		val = strings.Trim(val, `"'`)
		out = append(out, kv{key, val})
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// Validate checks configuration values and resolves the timezone.
func (c *Config) Validate() error {
	if strings.TrimSpace(c.Bind) == "" {
		return errors.New("bind address must not be empty")
	}
	host, port, err := net.SplitHostPort(c.Bind)
	if err != nil {
		return fmt.Errorf("invalid bind address: %w", err)
	}
	p, err := strconv.Atoi(port)
	if err != nil || p < 1 || p > 65535 {
		return errors.New("invalid bind port")
	}
	_ = host
	if strings.TrimSpace(c.DBPath) == "" {
		return errors.New("database path must not be empty")
	}
	loc, err := time.LoadLocation(c.Timezone)
	if err != nil {
		return fmt.Errorf("invalid timezone %q: %w", c.Timezone, err)
	}
	c.Location = loc
	if c.PollInterval < MinPollInterval {
		return fmt.Errorf("poll interval must be at least %s", MinPollInterval)
	}
	if c.SSDPTimeout <= 0 || c.SSDPTimeout > 30*time.Second {
		return errors.New("ssdp timeout must be between 0 and 30s")
	}
	if c.HTTPTimeout <= 0 || c.HTTPTimeout > 60*time.Second {
		return errors.New("http timeout must be between 0 and 60s")
	}
	if c.RetentionDays < 7 {
		return errors.New("retention days must be at least 7")
	}
	if err := validateURL("upnp description url", c.DescriptionURL); err != nil {
		return err
	}
	if err := validateURL("upnp control url", c.ControlURL); err != nil {
		return err
	}
	if (c.AuthBasicUser == "") != (c.AuthBasicPass == "") {
		return errors.New("both basic auth user and password must be set")
	}
	switch c.LogLevel {
	case "", "debug", "info", "warn", "error":
	default:
		return fmt.Errorf("invalid log level %q", c.LogLevel)
	}
	// Warn when serving beyond loopback without authentication.
	ip := net.ParseIP(host)
	if c.AuthToken == "" && c.AuthBasicUser == "" {
		if host == "" || host == "0.0.0.0" || host == "::" || (ip != nil && !ip.IsLoopback()) {
			c.Warnings = append(c.Warnings, "dashboard is listening on a non-loopback address without authentication; use it only on a trusted LAN or enable WANMETER_AUTH_TOKEN/WANMETER_AUTH_BASIC_USER")
		}
	}
	return nil
}

func validateURL(name, raw string) error {
	if raw == "" {
		return nil
	}
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("invalid %s: %w", name, err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("invalid %s: scheme must be http or https", name)
	}
	if u.Host == "" {
		return fmt.Errorf("invalid %s: host is required", name)
	}
	return nil
}

// AuthEnabled reports whether any optional authentication is configured.
func (c Config) AuthEnabled() bool {
	return c.AuthToken != "" || c.AuthBasicUser != ""
}
