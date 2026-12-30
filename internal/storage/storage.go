// Package storage implements the SQLite persistence layer for WanMeter.
package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

// Store wraps the SQLite database.
type Store struct {
	db   *sql.DB
	path string
}

// State is the persistent collector state (single row).
type State struct {
	OpeningRecordedAt   *time.Time
	OpeningReceived     int64
	OpeningSent         int64
	FirstRecordedAt     *time.Time
	LastSampleAt        *time.Time
	LastSuccessAt       *time.Time
	LastReceived        int64
	LastSent            int64
	AccumulatedReceived int64
	AccumulatedSent     int64
	LastDeltaReceived   int64
	LastDeltaSent       int64
	LastIntervalMS      int64
	LastError           string
	LastErrorAt         *time.Time
	ConsecutiveErrors   int
	ResetCount          int
	WrapCount           int
	UpdatedAt           *time.Time
}

// HasData reports whether at least one sample has been recorded.
func (s State) HasData() bool { return s.FirstRecordedAt != nil }

// TotalReceived is the all-time accumulated download counter including
// opening balance, completed counter epochs and the current epoch.
func (s State) TotalReceived() int64 {
	if !s.HasData() {
		return 0
	}
	return s.AccumulatedReceived + s.LastReceived
}

// TotalSent is the all-time accumulated upload counter.
func (s State) TotalSent() int64 {
	if !s.HasData() {
		return 0
	}
	return s.AccumulatedSent + s.LastSent
}

// Total is the all-time accumulated total bytes.
func (s State) Total() int64 { return s.TotalReceived() + s.TotalSent() }

// DailyRow is one persisted daily bucket.
type DailyRow struct {
	Date        string
	Received    int64
	Sent        int64
	SampleCount int64
	UpdatedAt   *time.Time
}

// HourlyRow is one persisted hourly bucket.
type HourlyRow struct {
	Date        string
	Hour        int
	Received    int64
	Sent        int64
	SampleCount int64
}

// Event is a collector event (reset, wrap, error, recovery).
type Event struct {
	ID            int64     `json:"id"`
	Timestamp     time.Time `json:"timestamp"`
	Type          string    `json:"type"`
	Direction     string    `json:"direction,omitempty"`
	Message       string    `json:"message"`
	PreviousValue int64     `json:"previous_value,omitempty"`
	NewValue      int64     `json:"new_value,omitempty"`
	Delta         int64     `json:"delta,omitempty"`
}

// Settings is the user-editable configuration stored in the database.
type Settings struct {
	Enabled             bool       `json:"quota_enabled"`
	TargetBytes         int64      `json:"quota_target_bytes"`
	ResetDay            int        `json:"reset_day"`
	Mode                string     `json:"mode"`
	PollIntervalSeconds int        `json:"poll_interval_seconds"`
	UpdatedAt           *time.Time `json:"updated_at,omitempty"`
}

// SampleUpdate is the computed result of one successful counter sample. It is
// produced by the collector inside ApplySample's transaction.
type SampleUpdate struct {
	Time          time.Time
	Date          string // local date YYYY-MM-DD
	Hour          int    // local hour 0-23
	Next          State
	DeltaReceived int64
	DeltaSent     int64
	Events        []Event
}

type queryer interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// Open opens the SQLite database, configures pragmas, and applies migrations.
func Open(path string) (*Store, error) {
	if strings.TrimSpace(path) == "" {
		return nil, errors.New("empty database path")
	}
	if path != ":memory:" {
		dir := filepath.Dir(path)
		if err := os.MkdirAll(dir, 0o750); err != nil {
			return nil, fmt.Errorf("create database directory: %w", err)
		}
	}
	dsn := path
	if path != ":memory:" {
		abs, err := filepath.Abs(path)
		if err != nil {
			return nil, err
		}
		u := &url.URL{Scheme: "file", Path: abs}
		q := u.Query()
		q.Add("_pragma", "busy_timeout(5000)")
		q.Add("_pragma", "journal_mode(WAL)")
		q.Add("_pragma", "synchronous(NORMAL)")
		q.Add("_pragma", "foreign_keys(1)")
		u.RawQuery = q.Encode()
		dsn = u.String()
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(4)
	s := &Store{db: db, path: path}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}
	if err := s.migrate(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate database: %w", err)
	}
	return s, nil
}

// Close closes the database.
func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

// Path returns the configured database path.
func (s *Store) Path() string { return s.path }

// Ping verifies the database is readable.
func (s *Store) Ping(ctx context.Context) error {
	var one int
	return s.db.QueryRowContext(ctx, "SELECT 1").Scan(&one)
}

type migration struct {
	version int
	name    string
	stmts   []string
}

var migrations = []migration{
	{
		version: 1,
		name:    "initial schema",
		stmts: []string{
			`CREATE TABLE IF NOT EXISTS collector_state (
				id INTEGER PRIMARY KEY CHECK (id = 1),
				opening_recorded_at TEXT,
				opening_received INTEGER NOT NULL DEFAULT 0,
				opening_sent INTEGER NOT NULL DEFAULT 0,
				first_recorded_at TEXT,
				last_sample_at TEXT,
				last_success_at TEXT,
				last_received INTEGER NOT NULL DEFAULT 0,
				last_sent INTEGER NOT NULL DEFAULT 0,
				accumulated_received INTEGER NOT NULL DEFAULT 0,
				accumulated_sent INTEGER NOT NULL DEFAULT 0,
				last_delta_received INTEGER NOT NULL DEFAULT 0,
				last_delta_sent INTEGER NOT NULL DEFAULT 0,
				last_interval_ms INTEGER NOT NULL DEFAULT 0,
				last_error TEXT NOT NULL DEFAULT '',
				last_error_at TEXT,
				consecutive_errors INTEGER NOT NULL DEFAULT 0,
				reset_count INTEGER NOT NULL DEFAULT 0,
				wrap_count INTEGER NOT NULL DEFAULT 0,
				updated_at TEXT
			)`,
			`INSERT OR IGNORE INTO collector_state (id) VALUES (1)`,
			`CREATE TABLE IF NOT EXISTS daily_usage (
				date TEXT PRIMARY KEY,
				received INTEGER NOT NULL DEFAULT 0,
				sent INTEGER NOT NULL DEFAULT 0,
				sample_count INTEGER NOT NULL DEFAULT 0,
				updated_at TEXT
			)`,
			`CREATE TABLE IF NOT EXISTS hourly_usage (
				date TEXT NOT NULL,
				hour INTEGER NOT NULL CHECK (hour BETWEEN 0 AND 23),
				received INTEGER NOT NULL DEFAULT 0,
				sent INTEGER NOT NULL DEFAULT 0,
				sample_count INTEGER NOT NULL DEFAULT 0,
				updated_at TEXT,
				PRIMARY KEY (date, hour)
			)`,
			`CREATE TABLE IF NOT EXISTS collector_events (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				ts TEXT NOT NULL,
				type TEXT NOT NULL,
				direction TEXT NOT NULL DEFAULT '',
				message TEXT NOT NULL,
				previous_value INTEGER NOT NULL DEFAULT 0,
				new_value INTEGER NOT NULL DEFAULT 0,
				delta INTEGER NOT NULL DEFAULT 0
			)`,
			`CREATE INDEX IF NOT EXISTS idx_events_ts ON collector_events (ts)`,
			`CREATE TABLE IF NOT EXISTS settings (
				id INTEGER PRIMARY KEY CHECK (id = 1),
				quota_enabled INTEGER NOT NULL DEFAULT 0,
				quota_target_bytes INTEGER NOT NULL DEFAULT 0,
				reset_day INTEGER NOT NULL DEFAULT 1,
				mode TEXT NOT NULL DEFAULT 'total',
				updated_at TEXT
			)`,
			`INSERT OR IGNORE INTO settings (id) VALUES (1)`,
		},
	},
	{
		version: 2,
		name:    "collector poll interval setting",
		stmts: []string{
			`ALTER TABLE settings ADD COLUMN poll_interval_seconds INTEGER NOT NULL DEFAULT 0`,
		},
	},
}

func (s *Store) migrate(ctx context.Context) error {
	if _, err := s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version INTEGER PRIMARY KEY,
		name TEXT NOT NULL,
		applied_at TEXT NOT NULL
	)`); err != nil {
		return err
	}
	for _, m := range migrations {
		var exists int
		err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations WHERE version = ?`, m.version).Scan(&exists)
		if err != nil {
			return err
		}
		if exists > 0 {
			continue
		}
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		for _, stmt := range m.stmts {
			if _, err := tx.ExecContext(ctx, stmt); err != nil {
				tx.Rollback()
				return fmt.Errorf("migration %d (%s): %w", m.version, m.name, err)
			}
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO schema_migrations(version, name, applied_at) VALUES (?, ?, ?)`, m.version, m.name, formatTS(time.Now().UTC())); err != nil {
			tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}

// SchemaVersion returns the highest applied migration version.
func (s *Store) SchemaVersion(ctx context.Context) (int, error) {
	var v sql.NullInt64
	if err := s.db.QueryRowContext(ctx, `SELECT MAX(version) FROM schema_migrations`).Scan(&v); err != nil {
		return 0, err
	}
	if !v.Valid {
		return 0, nil
	}
	return int(v.Int64), nil
}

func formatTS(t time.Time) string {
	return t.UTC().Format(time.RFC3339Nano)
}

func parseTS(raw sql.NullString) *time.Time {
	if !raw.Valid || strings.TrimSpace(raw.String) == "" {
		return nil
	}
	t, err := time.Parse(time.RFC3339Nano, raw.String)
	if err != nil {
		t, err = time.Parse(time.RFC3339, raw.String)
		if err != nil {
			return nil
		}
	}
	return &t
}

func tsValue(t *time.Time) any {
	if t == nil || t.IsZero() {
		return nil
	}
	return formatTS(*t)
}

func nullableTS(t *time.Time) string {
	if t == nil || t.IsZero() {
		return ""
	}
	return formatTS(*t)
}

const stateColumns = `opening_recorded_at, opening_received, opening_sent,
	first_recorded_at, last_sample_at, last_success_at,
	last_received, last_sent, accumulated_received, accumulated_sent,
	last_delta_received, last_delta_sent, last_interval_ms,
	last_error, last_error_at, consecutive_errors, reset_count, wrap_count, updated_at`

func scanState(row interface{ Scan(dest ...any) error }) (State, error) {
	var (
		st                                                         State
		openingAt, firstAt, lastSampleAt, lastSuccessAt, lastErrAt sql.NullString
		updatedAt                                                  sql.NullString
		lastError                                                  sql.NullString
	)
	err := row.Scan(
		&openingAt, &st.OpeningReceived, &st.OpeningSent,
		&firstAt, &lastSampleAt, &lastSuccessAt,
		&st.LastReceived, &st.LastSent, &st.AccumulatedReceived, &st.AccumulatedSent,
		&st.LastDeltaReceived, &st.LastDeltaSent, &st.LastIntervalMS,
		&lastError, &lastErrAt, &st.ConsecutiveErrors, &st.ResetCount, &st.WrapCount, &updatedAt,
	)
	if err != nil {
		return st, err
	}
	st.OpeningRecordedAt = parseTS(openingAt)
	st.FirstRecordedAt = parseTS(firstAt)
	st.LastSampleAt = parseTS(lastSampleAt)
	st.LastSuccessAt = parseTS(lastSuccessAt)
	st.LastErrorAt = parseTS(lastErrAt)
	st.UpdatedAt = parseTS(updatedAt)
	if lastError.Valid {
		st.LastError = lastError.String
	}
	return st, nil
}

// State loads the current collector state.
func (s *Store) State(ctx context.Context) (State, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+stateColumns+` FROM collector_state WHERE id = 1`)
	return scanState(row)
}

// ApplySample runs compute inside a transaction, then persists the updated
// collector state, daily/hourly aggregates, and events atomically.
func (s *Store) ApplySample(ctx context.Context, compute func(prev State) (SampleUpdate, error)) (SampleUpdate, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return SampleUpdate{}, err
	}
	defer tx.Rollback()
	row := tx.QueryRowContext(ctx, `SELECT `+stateColumns+` FROM collector_state WHERE id = 1`)
	prev, err := scanState(row)
	if err != nil {
		return SampleUpdate{}, fmt.Errorf("load collector state: %w", err)
	}
	upd, err := compute(prev)
	if err != nil {
		return SampleUpdate{}, err
	}
	if upd.Date == "" {
		return SampleUpdate{}, errors.New("sample date is empty")
	}
	if upd.Hour < 0 || upd.Hour > 23 {
		return SampleUpdate{}, errors.New("sample hour out of range")
	}
	if upd.DeltaReceived < 0 || upd.DeltaSent < 0 {
		return SampleUpdate{}, errors.New("negative delta is not allowed")
	}
	upd.Next.UpdatedAt = &upd.Time
	n := upd.Next
	_, err = tx.ExecContext(ctx, `UPDATE collector_state SET
		opening_recorded_at = ?, opening_received = ?, opening_sent = ?,
		first_recorded_at = ?, last_sample_at = ?, last_success_at = ?,
		last_received = ?, last_sent = ?, accumulated_received = ?, accumulated_sent = ?,
		last_delta_received = ?, last_delta_sent = ?, last_interval_ms = ?,
		last_error = ?, last_error_at = ?, consecutive_errors = ?, reset_count = ?, wrap_count = ?, updated_at = ?
		WHERE id = 1`,
		tsValue(n.OpeningRecordedAt), n.OpeningReceived, n.OpeningSent,
		tsValue(n.FirstRecordedAt), tsValue(n.LastSampleAt), tsValue(n.LastSuccessAt),
		n.LastReceived, n.LastSent, n.AccumulatedReceived, n.AccumulatedSent,
		n.LastDeltaReceived, n.LastDeltaSent, n.LastIntervalMS,
		n.LastError, tsValue(n.LastErrorAt), n.ConsecutiveErrors, n.ResetCount, n.WrapCount, tsValue(n.UpdatedAt),
	)
	if err != nil {
		return SampleUpdate{}, fmt.Errorf("update collector state: %w", err)
	}
	nowStr := formatTS(upd.Time)
	if _, err := tx.ExecContext(ctx, `INSERT INTO daily_usage (date, received, sent, sample_count, updated_at)
		VALUES (?, ?, ?, 1, ?)
		ON CONFLICT(date) DO UPDATE SET
			received = received + excluded.received,
			sent = sent + excluded.sent,
			sample_count = sample_count + 1,
			updated_at = excluded.updated_at`,
		upd.Date, upd.DeltaReceived, upd.DeltaSent, nowStr); err != nil {
		return SampleUpdate{}, fmt.Errorf("upsert daily usage: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO hourly_usage (date, hour, received, sent, sample_count, updated_at)
		VALUES (?, ?, ?, ?, 1, ?)
		ON CONFLICT(date, hour) DO UPDATE SET
			received = received + excluded.received,
			sent = sent + excluded.sent,
			sample_count = sample_count + 1,
			updated_at = excluded.updated_at`,
		upd.Date, upd.Hour, upd.DeltaReceived, upd.DeltaSent, nowStr); err != nil {
		return SampleUpdate{}, fmt.Errorf("upsert hourly usage: %w", err)
	}
	for _, ev := range upd.Events {
		if _, err := tx.ExecContext(ctx, `INSERT INTO collector_events (ts, type, direction, message, previous_value, new_value, delta)
			VALUES (?, ?, ?, ?, ?, ?, ?)`,
			formatTS(upd.Time), ev.Type, ev.Direction, ev.Message, ev.PreviousValue, ev.NewValue, ev.Delta); err != nil {
			return SampleUpdate{}, fmt.Errorf("insert event: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return SampleUpdate{}, err
	}
	return upd, nil
}

// RecordError persists a collector polling error. An error event is stored
// only when transitioning from healthy to error, to avoid event spam.
func (s *Store) RecordError(ctx context.Context, at time.Time, message string) error {
	if len(message) > 1000 {
		message = message[:1000]
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	row := tx.QueryRowContext(ctx, `SELECT `+stateColumns+` FROM collector_state WHERE id = 1`)
	prev, err := scanState(row)
	if err != nil {
		return err
	}
	if prev.LastError == "" {
		if _, err := tx.ExecContext(ctx, `INSERT INTO collector_events (ts, type, direction, message, previous_value, new_value, delta)
			VALUES (?, 'error', '', ?, 0, 0, 0)`, formatTS(at), message); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE collector_state SET
		last_error = ?, last_error_at = ?, consecutive_errors = consecutive_errors + 1, updated_at = ?
		WHERE id = 1`, message, formatTS(at), formatTS(at)); err != nil {
		return err
	}
	return tx.Commit()
}

// ClearError clears the last error without recording a sample.
func (s *Store) ClearError(ctx context.Context, at time.Time) error {
	_, err := s.db.ExecContext(ctx, `UPDATE collector_state SET last_error = '', consecutive_errors = 0, updated_at = ? WHERE id = 1`, formatTS(at))
	return err
}

// DailyRange returns daily rows in [start, end] sorted by date.
func (s *Store) DailyRange(ctx context.Context, start, end string) ([]DailyRow, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT date, received, sent, sample_count, updated_at
		FROM daily_usage WHERE date >= ? AND date <= ? ORDER BY date ASC`, start, end)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []DailyRow
	for rows.Next() {
		var r DailyRow
		var upd sql.NullString
		if err := rows.Scan(&r.Date, &r.Received, &r.Sent, &r.SampleCount, &upd); err != nil {
			return nil, err
		}
		r.UpdatedAt = parseTS(upd)
		out = append(out, r)
	}
	return out, rows.Err()
}

// AllDaily returns every daily row sorted by date.
func (s *Store) AllDaily(ctx context.Context) ([]DailyRow, error) {
	return s.DailyRange(ctx, "0000-01-01", "9999-12-31")
}

// HourlyDate returns all persisted hourly rows for a local date.
func (s *Store) HourlyDate(ctx context.Context, date string) ([]HourlyRow, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT date, hour, received, sent, sample_count
		FROM hourly_usage WHERE date = ? ORDER BY hour ASC`, date)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []HourlyRow
	for rows.Next() {
		var r HourlyRow
		if err := rows.Scan(&r.Date, &r.Hour, &r.Received, &r.Sent, &r.SampleCount); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// Settings loads the settings row.
func (s *Store) Settings(ctx context.Context) (Settings, error) {
	var st Settings
	var enabled int
	var upd sql.NullString
	err := s.db.QueryRowContext(ctx, `SELECT quota_enabled, quota_target_bytes, reset_day, mode, poll_interval_seconds, updated_at FROM settings WHERE id = 1`).
		Scan(&enabled, &st.TargetBytes, &st.ResetDay, &st.Mode, &st.PollIntervalSeconds, &upd)
	if err != nil {
		return st, err
	}
	st.Enabled = enabled != 0
	st.UpdatedAt = parseTS(upd)
	if st.ResetDay == 0 {
		st.ResetDay = 1
	}
	if st.Mode == "" {
		st.Mode = "total"
	}
	return st, nil
}

// ValidateSettings checks settings constraints.
func ValidateSettings(st Settings) error {
	if st.ResetDay < 1 || st.ResetDay > 28 {
		return errors.New("reset_day must be between 1 and 28")
	}
	switch st.Mode {
	case "download", "total":
	default:
		return errors.New("mode must be download or total")
	}
	if st.TargetBytes < 0 {
		return errors.New("quota_target_bytes must not be negative")
	}
	const maxTarget = int64(1_000_000_000_000_000) // 1000 TB
	if st.TargetBytes > maxTarget {
		return errors.New("quota_target_bytes is too large")
	}
	if st.Enabled && st.TargetBytes == 0 {
		return errors.New("quota target must be greater than zero when quota is enabled")
	}
	if st.PollIntervalSeconds != 0 && (st.PollIntervalSeconds < 10 || st.PollIntervalSeconds > 3600) {
		return errors.New("poll_interval_seconds must be 0 (use config) or between 10 and 3600")
	}
	return nil
}

// SaveSettings validates and stores settings.
func (s *Store) SaveSettings(ctx context.Context, st Settings, at time.Time) (Settings, error) {
	if err := ValidateSettings(st); err != nil {
		return Settings{}, err
	}
	enabled := 0
	if st.Enabled {
		enabled = 1
	}
	_, err := s.db.ExecContext(ctx, `UPDATE settings SET quota_enabled = ?, quota_target_bytes = ?, reset_day = ?, mode = ?, poll_interval_seconds = ?, updated_at = ? WHERE id = 1`,
		enabled, st.TargetBytes, st.ResetDay, st.Mode, st.PollIntervalSeconds, formatTS(at))
	if err != nil {
		return Settings{}, err
	}
	st.UpdatedAt = &at
	return st, nil
}

// RecentEvents returns newest events first.
func (s *Store) RecentEvents(ctx context.Context, limit int) ([]Event, error) {
	if limit <= 0 || limit > 500 {
		limit = 50
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id, ts, type, direction, message, previous_value, new_value, delta
		FROM collector_events ORDER BY id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Event
	for rows.Next() {
		var ev Event
		var ts string
		if err := rows.Scan(&ev.ID, &ts, &ev.Type, &ev.Direction, &ev.Message, &ev.PreviousValue, &ev.NewValue, &ev.Delta); err != nil {
			return nil, err
		}
		if t, err := time.Parse(time.RFC3339Nano, ts); err == nil {
			ev.Timestamp = t
		}
		out = append(out, ev)
	}
	return out, rows.Err()
}

// Prune deletes hourly buckets older than olderDate and events older than
// olderThan. Daily aggregates are never deleted.
func (s *Store) Prune(ctx context.Context, olderDate string, olderThan time.Time) (int64, int64, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, 0, err
	}
	defer tx.Rollback()
	res1, err := tx.ExecContext(ctx, `DELETE FROM hourly_usage WHERE date < ?`, olderDate)
	if err != nil {
		return 0, 0, err
	}
	n1, _ := res1.RowsAffected()
	res2, err := tx.ExecContext(ctx, `DELETE FROM collector_events WHERE ts < ?`, formatTS(olderThan))
	if err != nil {
		return 0, 0, err
	}
	n2, _ := res2.RowsAffected()
	if err := tx.Commit(); err != nil {
		return 0, 0, err
	}
	return n1, n2, nil
}
