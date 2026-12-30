package httpapi

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"wanmeter/internal/collector"
	"wanmeter/internal/config"
	"wanmeter/internal/storage"
)

type testEnv struct {
	store *storage.Store
	cfg   config.Config
	api   *Server
	srv   *httptest.Server
	now   time.Time
	loc   *time.Location
}

func newTestEnv(t *testing.T, seed bool) *testEnv {
	t.Helper()
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	cfg.DBPath = filepath.Join(t.TempDir(), "wanmeter.db")
	cfg.Bind = "127.0.0.1:8091"
	cfg.Location = loc
	store, err := storage.Open(cfg.DBPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	now := time.Date(2026, 12, 30, 10, 0, 0, 0, loc)
	env := &testEnv{store: store, cfg: cfg, now: now, loc: loc}
	if seed {
		seedRealistic(t, env)
	}
	api := New(cfg, store, nil, "test")
	api.SetClock(func() time.Time { return env.now })
	env.api = api
	env.srv = httptest.NewServer(api.Handler())
	t.Cleanup(env.srv.Close)
	return env
}

func applyAt(t *testing.T, env *testEnv, at time.Time, rx, tx int64) {
	t.Helper()
	_, err := env.store.ApplySample(context.Background(), func(prev storage.State) (storage.SampleUpdate, error) {
		return collector.ComputeSample(prev, collector.Reading{Received: rx, Sent: tx}, at, env.loc)
	})
	if err != nil {
		t.Fatal(err)
	}
}

func seedRealistic(t *testing.T, env *testEnv) {
	t.Helper()
	// Opening counters: download 3.904 GB, upload 1.700 GB.
	rx := int64(3_904_000_000)
	tx := int64(1_700_000_000)
	applyAt(t, env, time.Date(2026, 12, 10, 8, 0, 0, 0, env.loc), rx, tx)
	rx += 1_000_000
	tx += 500_000
	applyAt(t, env, time.Date(2026, 12, 10, 9, 0, 0, 0, env.loc), rx, tx)
	rx += 2_000_000
	tx += 1_000_000
	applyAt(t, env, time.Date(2026, 12, 11, 9, 0, 0, 0, env.loc), rx, tx)
	rx += 3_000_000
	tx += 1_500_000
	applyAt(t, env, time.Date(2026, 12, 29, 9, 0, 0, 0, env.loc), rx, tx)
	rx += 4_000_000
	tx += 2_000_000
	applyAt(t, env, time.Date(2026, 12, 30, 9, 59, 0, 0, env.loc), rx, tx)
}

func (e *testEnv) request(t *testing.T, method, path string, body []byte, headers map[string]string) *http.Response {
	t.Helper()
	var rd io.Reader
	if body != nil {
		rd = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, e.srv.URL+path, rd)
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func decodeJSON(t *testing.T, resp *http.Response) map[string]any {
	t.Helper()
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatalf("invalid JSON (status %d): %s: %v", resp.StatusCode, data, err)
	}
	return out
}

func TestHealthReadyStatus(t *testing.T) {
	env := newTestEnv(t, true)
	resp := env.request(t, http.MethodGet, "/api/health", nil, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("health status = %d", resp.StatusCode)
	}
	health := decodeJSON(t, resp)
	if health["status"] != "ok" {
		t.Fatalf("health = %v", health)
	}

	resp = env.request(t, http.MethodGet, "/api/ready", nil, nil)
	ready := decodeJSON(t, resp)
	if resp.StatusCode != http.StatusOK || ready["status"] != "ready" || ready["database"] != "ok" {
		t.Fatalf("ready status=%d body=%v", resp.StatusCode, ready)
	}

	resp = env.request(t, http.MethodGet, "/api/status", nil, nil)
	status := decodeJSON(t, resp)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status code %d", resp.StatusCode)
	}
	if status["collector_healthy"] != true || status["collector_state"] != "ok" {
		t.Fatalf("collector status = %v/%v", status["collector_healthy"], status["collector_state"])
	}
	total := status["total_accumulated"].(map[string]any)
	if int64(total["total"].(float64)) != 5_619_000_000 {
		t.Fatalf("total accumulated = %v", total)
	}
	if int64(total["received"].(float64)) != 3_914_000_000 || int64(total["sent"].(float64)) != 1_705_000_000 {
		t.Fatalf("total split = %v", total)
	}
	opening := status["opening_balance"].(map[string]any)
	if opening["known"] != true || int64(opening["total"].(float64)) != 5_604_000_000 {
		t.Fatalf("opening = %v", opening)
	}
	if status["local_date"] != "2026-12-30" || status["timezone"] != "Asia/Jakarta" {
		t.Fatalf("local date/timezone = %v/%v", status["local_date"], status["timezone"])
	}
	if int64(status["reset_count"].(float64)) != 0 || int64(status["wrap_count"].(float64)) != 0 {
		t.Fatalf("reset/wrap = %v/%v", status["reset_count"], status["wrap_count"])
	}
	if status["has_data"] != true || status["stale"] != false {
		t.Fatalf("has_data/stale = %v/%v", status["has_data"], status["stale"])
	}
	events := status["recent_events"].([]any)
	if len(events) == 0 {
		t.Fatal("expected recent events")
	}
	if int64(status["last_delta"].(map[string]any)["total"].(float64)) != 6_000_000 {
		t.Fatalf("last delta = %v", status["last_delta"])
	}
}

func TestStatusNoDataAndCollectorError(t *testing.T) {
	env := newTestEnv(t, false)
	resp := env.request(t, http.MethodGet, "/api/status", nil, nil)
	status := decodeJSON(t, resp)
	if status["has_data"] != false || status["collector_state"] != "no_data" {
		t.Fatalf("empty status = %v", status)
	}
	total := status["total_accumulated"].(map[string]any)
	if int64(total["total"].(float64)) != 0 {
		t.Fatalf("empty total = %v", total)
	}
	// Collector error must not break API readiness.
	if err := env.store.RecordError(context.Background(), env.now, "router timeout"); err != nil {
		t.Fatal(err)
	}
	resp = env.request(t, http.MethodGet, "/api/status", nil, nil)
	status = decodeJSON(t, resp)
	if status["collector_state"] != "error" || status["collector_healthy"] != false {
		t.Fatalf("error status = %v", status)
	}
	if status["last_error"] != "router timeout" {
		t.Fatalf("last_error = %v", status["last_error"])
	}
	resp = env.request(t, http.MethodGet, "/api/ready", nil, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("ready should still be 200 when collector errors, got %d", resp.StatusCode)
	}
	decodeJSON(t, resp)
	resp = env.request(t, http.MethodGet, "/api/usage", nil, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("usage should work with collector error, got %d", resp.StatusCode)
	}
	decodeJSON(t, resp)
}

func TestUsageEndpointOpeningAndRanges(t *testing.T) {
	env := newTestEnv(t, true)

	// Range including opening date.
	resp := env.request(t, http.MethodGet, "/api/usage?start=2026-12-10&end=2026-12-10", nil, nil)
	u := decodeJSON(t, resp)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("usage status = %d body=%v", resp.StatusCode, u)
	}
	rng := u["range"].(map[string]any)
	if rng["opening_included"] != true {
		t.Fatalf("opening should be included: %v", rng)
	}
	if int64(rng["total"].(map[string]any)["total"].(float64)) != 5_605_500_000 {
		t.Fatalf("range total = %v", rng["total"])
	}
	if int64(rng["opening"].(map[string]any)["total"].(float64)) != 5_604_000_000 {
		t.Fatalf("range opening = %v", rng["opening"])
	}
	if int64(rng["delta"].(map[string]any)["total"].(float64)) != 1_500_000 {
		t.Fatalf("range delta = %v", rng["delta"])
	}
	today := u["today"].(map[string]any)
	if int64(today["total"].(map[string]any)["total"].(float64)) != 6_000_000 {
		t.Fatalf("today = %v", today)
	}
	month := u["month"].(map[string]any)
	if int64(month["total"].(map[string]any)["total"].(float64)) != 5_619_000_000 {
		t.Fatalf("month total = %v", month["total"])
	}
	if month["opening_included"] != true || int64(month["days_recorded"].(float64)) != 4 {
		t.Fatalf("month meta = %v", month)
	}
	if int64(u["total_accumulated"].(map[string]any)["total"].(float64)) != 5_619_000_000 {
		t.Fatalf("total accumulated = %v", u["total_accumulated"])
	}

	// Range after opening date must not include opening again.
	resp = env.request(t, http.MethodGet, "/api/usage?start=2026-12-11&end=2026-12-29", nil, nil)
	u = decodeJSON(t, resp)
	rng = u["range"].(map[string]any)
	if rng["opening_included"] != false {
		t.Fatalf("opening must not be included after opening date: %v", rng)
	}
	if int64(rng["total"].(map[string]any)["total"].(float64)) != 7_500_000 {
		t.Fatalf("range total = %v", rng["total"])
	}
	if int64(rng["days_recorded"].(float64)) != 2 || int64(rng["days_in_range"].(float64)) != 19 {
		t.Fatalf("days recorded/range = %v/%v", rng["days_recorded"], rng["days_in_range"])
	}
	if int64(rng["average_per_day"].(map[string]any)["total"].(float64)) != 3_750_000 {
		t.Fatalf("average per day = %v", rng["average_per_day"])
	}
	// Opening balance is still reported separately.
	if u["opening"].(map[string]any)["recorded_date"] != "2026-12-10" {
		t.Fatalf("opening metadata = %v", u["opening"])
	}
}

func TestUsageValidation(t *testing.T) {
	env := newTestEnv(t, true)
	cases := []string{
		"/api/usage?start=2026-12-01",
		"/api/usage?start=2026-13-01&end=2026-12-31",
		"/api/usage?start=2026-12-31&end=2026-12-01",
		"/api/usage?start=2024-01-01&end=2025-01-01",
		"/api/usage/daily?start=bad&end=2026-12-31",
		"/api/usage/hourly?date=2026-02-30",
		"/api/usage/monthly?start=2020-01-01&end=2026-01-02",
	}
	for _, path := range cases {
		resp := env.request(t, http.MethodGet, path, nil, nil)
		body := decodeJSON(t, resp)
		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want 400", path, resp.StatusCode)
		}
		if _, ok := body["error"].(map[string]any); !ok {
			t.Errorf("%s: missing JSON error envelope: %v", path, body)
		}
	}
}

func TestDailyHourlyMonthlyAndExport(t *testing.T) {
	env := newTestEnv(t, true)
	resp := env.request(t, http.MethodGet, "/api/usage/daily?start=2026-12-10&end=2026-12-12", nil, nil)
	daily := decodeJSON(t, resp)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("daily status %d", resp.StatusCode)
	}
	days := daily["days"].([]any)
	if len(days) != 3 {
		t.Fatalf("expected 3 days, got %d", len(days))
	}
	d10 := days[0].(map[string]any)
	if d10["recorded"] != true || d10["is_opening_date"] != true || d10["opening"] == nil {
		t.Fatalf("day10 wrong: %v", d10)
	}
	if int64(d10["total"].(float64)) != 1_500_000 || int64(d10["total_including_opening"].(float64)) != 5_605_500_000 {
		t.Fatalf("day10 totals wrong: %v", d10)
	}
	d11 := days[1].(map[string]any)
	if d11["recorded"] != true || int64(d11["total"].(float64)) != 3_000_000 {
		t.Fatalf("day11 wrong: %v", d11)
	}
	d12 := days[2].(map[string]any)
	if d12["recorded"] != false || int64(d12["total"].(float64)) != 0 {
		t.Fatalf("day12 should be no-data: %v", d12)
	}

	resp = env.request(t, http.MethodGet, "/api/usage/hourly?date=2026-12-30", nil, nil)
	hourly := decodeJSON(t, resp)
	hours := hourly["hours"].([]any)
	if len(hours) != 24 {
		t.Fatalf("expected 24 hours, got %d", len(hours))
	}
	h9 := hours[9].(map[string]any)
	if h9["recorded"] != true || int64(h9["received"].(float64)) != 4_000_000 || int64(h9["sent"].(float64)) != 2_000_000 {
		t.Fatalf("hour 9 wrong: %v", h9)
	}
	if hourly["opening"] != nil {
		t.Fatalf("opening should not be on 12-30: %v", hourly["opening"])
	}
	resp = env.request(t, http.MethodGet, "/api/usage/hourly?date=2026-12-10", nil, nil)
	hourlyOpen := decodeJSON(t, resp)
	if hourlyOpen["opening"] == nil {
		t.Fatal("expected opening note on opening date hourly response")
	}

	resp = env.request(t, http.MethodGet, "/api/usage/monthly", nil, nil)
	monthly := decodeJSON(t, resp)
	months := monthly["months"].([]any)
	if len(months) != 1 {
		t.Fatalf("expected 1 month, got %d: %v", len(months), months)
	}
	m := months[0].(map[string]any)
	if m["month"] != "2026-12" || m["opening_included"] != true || int64(m["total_including_opening"].(float64)) != 5_619_000_000 {
		t.Fatalf("month wrong: %v", m)
	}
	if int64(m["days_recorded"].(float64)) != 4 {
		t.Fatalf("month days recorded = %v", m["days_recorded"])
	}

	resp = env.request(t, http.MethodGet, "/api/export.csv?start=2026-12-10&end=2026-12-12", nil, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(resp.Header.Get("Content-Type"), "text/csv") {
		t.Fatalf("csv status/type = %d/%s", resp.StatusCode, resp.Header.Get("Content-Type"))
	}
	csvData, err := csv.NewReader(resp.Body).ReadAll()
	resp.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	if len(csvData) != 4 { // header + 3 days
		t.Fatalf("csv rows = %d: %v", len(csvData), csvData)
	}
	if csvData[1][0] != "2026-12-10" || csvData[1][6] != "3904000000" || csvData[1][7] != "1700000000" {
		t.Fatalf("csv opening row wrong: %v", csvData[1])
	}
	if csvData[3][4] != "false" {
		t.Fatalf("csv no-data row wrong: %v", csvData[3])
	}
}

func TestSettingsAndQuota(t *testing.T) {
	env := newTestEnv(t, true)
	resp := env.request(t, http.MethodGet, "/api/settings", nil, nil)
	settings := decodeJSON(t, resp)
	if settings["quota_enabled"] != false || settings["reset_day"].(float64) != 1 || settings["mode"] != "total" {
		t.Fatalf("defaults = %v", settings)
	}
	body := []byte(`{"quota_enabled":true,"quota_target_gb":1,"reset_day":15,"mode":"total"}`)
	resp = env.request(t, http.MethodPut, "/api/settings", body, nil)
	saved := decodeJSON(t, resp)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("put settings status %d: %v", resp.StatusCode, saved)
	}
	if saved["quota_enabled"] != true || int64(saved["quota_target_bytes"].(float64)) != 1_000_000_000 || saved["reset_day"].(float64) != 15 {
		t.Fatalf("saved = %v", saved)
	}
	resp = env.request(t, http.MethodGet, "/api/quota", nil, nil)
	quota := decodeJSON(t, resp)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("quota status %d: %v", resp.StatusCode, quota)
	}
	if quota["period_start"] != "2026-12-15" || quota["period_end"] != "2027-01-14" {
		t.Fatalf("quota period = %v..%v", quota["period_start"], quota["period_end"])
	}
	if int64(quota["used_bytes"].(float64)) != 10_500_000 {
		t.Fatalf("quota used = %v", quota["used_bytes"])
	}
	if int64(quota["remaining_bytes"].(float64)) != 989_500_000 {
		t.Fatalf("quota remaining = %v", quota["remaining_bytes"])
	}
	if int64(quota["average_per_day"].(float64)) != 5_250_000 || int64(quota["projected_bytes"].(float64)) != 162_750_000 {
		t.Fatalf("quota avg/projection = %v/%v", quota["average_per_day"], quota["projected_bytes"])
	}
	if quota["warning_level"] != "ok" || quota["opening_included"] != false {
		t.Fatalf("quota warning/opening = %v/%v", quota["warning_level"], quota["opening_included"])
	}

	// Download-only mode with 10 MB target uses 7 MB (70%).
	resp = env.request(t, http.MethodPut, "/api/settings", []byte(`{"quota_target_gb":0.01,"mode":"download"}`), nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("update settings failed: %d", resp.StatusCode)
	}
	decodeJSON(t, resp)
	resp = env.request(t, http.MethodGet, "/api/quota", nil, nil)
	quota = decodeJSON(t, resp)
	if quota["warning_level"] != "ok" || int64(quota["used_bytes"].(float64)) != 7_000_000 {
		t.Fatalf("download-only quota unexpected: %v", quota)
	}
	// Total mode with the same 10 MB target uses 10.5 MB -> exceeded.
	resp = env.request(t, http.MethodPut, "/api/settings", []byte(`{"mode":"total"}`), nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("update settings failed: %d", resp.StatusCode)
	}
	decodeJSON(t, resp)
	resp = env.request(t, http.MethodGet, "/api/quota", nil, nil)
	quota = decodeJSON(t, resp)
	if quota["warning_level"] != "exceeded" || int64(quota["remaining_bytes"].(float64)) != 0 {
		t.Fatalf("expected exceeded quota: %v", quota)
	}

	// Validation errors.
	badBodies := []string{
		`{"reset_day":29}`,
		`{"mode":"sideways"}`,
		`{"unknown_field":1}`,
		`{"quota_target_gb":-1}`,
		`{"quota_enabled":true,"quota_target_gb":0}`,
		`{"quota_target_gb":1,"quota_target_bytes":1000}`,
		`not json`,
	}
	for _, b := range badBodies {
		resp := env.request(t, http.MethodPut, "/api/settings", []byte(b), nil)
		body := decodeJSON(t, resp)
		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("body %s: status %d, want 400", b, resp.StatusCode)
		}
		if _, ok := body["error"]; !ok {
			t.Errorf("body %s: missing error envelope", b)
		}
	}
}

func TestPollIntervalSettingUpdatesSource(t *testing.T) {
	env := newTestEnv(t, true)
	current := 60 * time.Second
	var updated time.Duration
	env.api.SetPollIntervalProvider(func() time.Duration { return current })
	env.api.SetPollIntervalUpdater(func(d time.Duration) {
		updated = d
		current = d
	})
	resp := env.request(t, http.MethodGet, "/api/status", nil, nil)
	status := decodeJSON(t, resp)
	if status["poll_interval_seconds"].(float64) != 60 {
		t.Fatalf("initial poll interval = %v", status["poll_interval_seconds"])
	}
	resp = env.request(t, http.MethodPut, "/api/settings", []byte(`{"poll_interval_seconds":10}`), nil)
	saved := decodeJSON(t, resp)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("put poll interval status %d: %v", resp.StatusCode, saved)
	}
	if saved["poll_interval_seconds"].(float64) != 10 || updated != 10*time.Second {
		t.Fatalf("saved/updated = %v/%s", saved["poll_interval_seconds"], updated)
	}
	resp = env.request(t, http.MethodGet, "/api/status", nil, nil)
	status = decodeJSON(t, resp)
	if status["poll_interval_seconds"].(float64) != 10 {
		t.Fatalf("status poll interval after update = %v", status["poll_interval_seconds"])
	}
	stored, err := env.store.Settings(context.Background())
	if err != nil || stored.PollIntervalSeconds != 10 {
		t.Fatalf("persisted poll interval = %d err=%v", stored.PollIntervalSeconds, err)
	}
	for _, bad := range []string{`{"poll_interval_seconds":5}`, `{"poll_interval_seconds":4000}`} {
		resp := env.request(t, http.MethodPut, "/api/settings", []byte(bad), nil)
		body := decodeJSON(t, resp)
		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("body %s: status %d, want 400: %v", bad, resp.StatusCode, body)
		}
	}
}

func TestAuthProtectsEndpointsAndWrite(t *testing.T) {
	env := newTestEnv(t, true)
	cfg := env.cfg
	cfg.AuthToken = "test-token-value"
	api := New(cfg, env.store, nil, "test")
	api.SetClock(func() time.Time { return env.now })
	srv := httptest.NewServer(api.Handler())
	defer srv.Close()
	env.srv = srv

	resp := env.request(t, http.MethodGet, "/api/status", nil, nil)
	body := decodeJSON(t, resp)
	if resp.StatusCode != http.StatusUnauthorized || body["error"].(map[string]any)["code"] != "unauthorized" {
		t.Fatalf("unauthenticated status = %d %v", resp.StatusCode, body)
	}
	if !strings.Contains(resp.Header.Get("WWW-Authenticate"), "Basic") {
		t.Fatalf("missing WWW-Authenticate header")
	}
	resp = env.request(t, http.MethodPut, "/api/settings", []byte(`{"reset_day":2}`), nil)
	decodeJSON(t, resp)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauthenticated PUT status = %d", resp.StatusCode)
	}
	resp = env.request(t, http.MethodGet, "/api/status", nil, map[string]string{"Authorization": "Bearer test-token-value"})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("bearer auth failed: %d", resp.StatusCode)
	}
	decodeJSON(t, resp)
	req, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/status", nil)
	req.SetBasicAuth("wanmeter", "test-token-value")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("basic auth with token failed: %d", resp.StatusCode)
	}
	decodeJSON(t, resp)
	resp = env.request(t, http.MethodPut, "/api/settings", []byte(`{"reset_day":2}`), map[string]string{"Authorization": "Bearer test-token-value"})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("authorized PUT failed: %d", resp.StatusCode)
	}
	decodeJSON(t, resp)
}

func TestStaticFrontendServedAndNotFoundJSON(t *testing.T) {
	env := newTestEnv(t, false)
	resp := env.request(t, http.MethodGet, "/", nil, nil)
	data, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(data), "Penggunaan Internet Rumah") {
		t.Fatalf("index not served correctly: status=%d", resp.StatusCode)
	}
	if !strings.Contains(resp.Header.Get("Content-Type"), "text/html") {
		t.Fatalf("index content-type = %s", resp.Header.Get("Content-Type"))
	}
	if resp.Header.Get("Content-Security-Policy") == "" {
		t.Fatal("missing CSP header")
	}
	for _, ext := range []string{"http://", "https://"} {
		if strings.Contains(string(data), ext+"cdn") {
			t.Fatalf("external CDN reference found in index")
		}
	}
	resp = env.request(t, http.MethodGet, "/api/nope", nil, nil)
	body := decodeJSON(t, resp)
	if resp.StatusCode != http.StatusNotFound || body["error"].(map[string]any)["code"] != "not_found" {
		t.Fatalf("unknown API response = %d %v", resp.StatusCode, body)
	}
	resp = env.request(t, http.MethodPost, "/api/usage", nil, nil)
	body = decodeJSON(t, resp)
	if resp.StatusCode != http.StatusMethodNotAllowed || body["error"].(map[string]any)["code"] != "method_not_allowed" {
		t.Fatalf("method not allowed response = %d %v", resp.StatusCode, body)
	}
}
