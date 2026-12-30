package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func envMap(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestLoadPriorityDefaultsEnvFileFlags(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "wanmeter.conf")
	content := strings.Join([]string{
		"# comment",
		"WANMETER_BIND=127.0.0.1:9100",
		"WANMETER_DB=/tmp/from-file.db",
		"WANMETER_POLL_INTERVAL=45s",
		"timezone=Asia/Makassar",
	}, "\n")
	if err := os.WriteFile(cfgPath, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	env := envMap(map[string]string{
		"WANMETER_BIND":          "127.0.0.1:9200",
		"WANMETER_POLL_INTERVAL": "30s",
	})
	cfg, err := Load([]string{"-config", cfgPath, "-bind", "127.0.0.1:9300"}, env)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Bind != "127.0.0.1:9300" {
		t.Errorf("bind = %q, want flag value", cfg.Bind)
	}
	if cfg.PollInterval != 30*time.Second {
		t.Errorf("poll = %s, want env value 30s", cfg.PollInterval)
	}
	if cfg.DBPath != "/tmp/from-file.db" {
		t.Errorf("db = %q, want file value", cfg.DBPath)
	}
	if cfg.Timezone != "Asia/Makassar" || cfg.Location == nil {
		t.Errorf("timezone = %q", cfg.Timezone)
	}
}

func TestLoadDefaults(t *testing.T) {
	cfg, err := Load(nil, envMap(map[string]string{}))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Bind != DefaultBind || cfg.DBPath != DefaultDBPath || cfg.Timezone != DefaultTimezone {
		t.Errorf("unexpected defaults: %+v", cfg)
	}
	if cfg.PollInterval != 60*time.Second || cfg.SSDPTimeout != 3*time.Second || cfg.HTTPTimeout != 5*time.Second {
		t.Errorf("unexpected timeouts: %+v", cfg)
	}
	if cfg.AuthEnabled() {
		t.Error("auth should be disabled by default")
	}
	if len(cfg.Warnings) == 0 {
		t.Error("expected non-loopback warning without auth")
	}
}

func TestValidationErrors(t *testing.T) {
	if _, err := Load([]string{"-poll-interval", "5s"}, envMap(nil)); err == nil {
		t.Error("expected poll interval minimum error")
	}
	if _, err := Load([]string{"-timezone", "Mars/Olympus"}, envMap(nil)); err == nil {
		t.Error("expected timezone error")
	}
	if _, err := Load([]string{"-upnp-description-url", "ftp://router/desc"}, envMap(nil)); err == nil {
		t.Error("expected URL scheme error")
	}
	if _, err := Load([]string{"-upnp-control-url", "javascript:alert(1)"}, envMap(nil)); err == nil {
		t.Error("expected control URL scheme error")
	}
	if _, err := Load([]string{"-bind", "nonsense"}, envMap(nil)); err == nil {
		t.Error("expected bind error")
	}
	if _, err := Load([]string{"-auth-basic-user", "onlyuser"}, envMap(nil)); err == nil {
		t.Error("expected basic auth pair error")
	}
}

func TestAuthEnabledSuppressesWarning(t *testing.T) {
	cfg, err := Load([]string{"-bind", "192.168.1.11:8091", "-auth-token", "test-token-value"}, envMap(nil))
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.AuthEnabled() {
		t.Error("auth should be enabled")
	}
	if len(cfg.Warnings) != 0 {
		t.Errorf("unexpected warnings: %v", cfg.Warnings)
	}
}
