package httpapi

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"wanmeter/internal/storage"
	"wanmeter/internal/usage"
)

const (
	maxDailyRangeDays   = 366
	maxMonthlyRangeDays = 366 * 5
	maxSettingsBody     = 16 << 10
)

type byteTotals struct {
	Received int64 `json:"received"`
	Sent     int64 `json:"sent"`
	Total    int64 `json:"total"`
}

type openingDTO struct {
	Known        bool    `json:"known"`
	RecordedAt   *string `json:"recorded_at,omitempty"`
	RecordedDate string  `json:"recorded_date,omitempty"`
	Received     int64   `json:"received"`
	Sent         int64   `json:"sent"`
	Total        int64   `json:"total"`
}

type periodDTO struct {
	Start             string     `json:"start"`
	End               string     `json:"end"`
	Delta             byteTotals `json:"delta"`
	Opening           byteTotals `json:"opening"`
	OpeningIncluded   bool       `json:"opening_included"`
	OpeningRecordedAt *string    `json:"opening_recorded_at,omitempty"`
	Total             byteTotals `json:"total"`
	DaysRecorded      int        `json:"days_recorded"`
	DaysInRange       int        `json:"days_in_range"`
	AveragePerDay     byteTotals `json:"average_per_day"`
}

func (s *Server) fmtTimePtr(t *time.Time) *string {
	if t == nil || t.IsZero() {
		return nil
	}
	v := t.In(s.loc).Format(time.RFC3339)
	return &v
}

func (s *Server) fmtTime(t time.Time) string {
	return t.In(s.loc).Format(time.RFC3339)
}

func (s *Server) openingBalance(state storage.State) usage.OpeningBalance {
	if state.OpeningRecordedAt == nil || !state.HasData() {
		return usage.OpeningBalance{}
	}
	return usage.OpeningBalance{
		Has:          true,
		RecordedDate: usage.DateInLocation(*state.OpeningRecordedAt, s.loc),
		RecordedAt:   state.OpeningRecordedAt.In(s.loc).Format(time.RFC3339),
		Received:     state.OpeningReceived,
		Sent:         state.OpeningSent,
	}
}

func toDayTotals(rows []storage.DailyRow) []usage.DayTotals {
	out := make([]usage.DayTotals, 0, len(rows))
	for _, r := range rows {
		out = append(out, usage.DayTotals{
			Date:        r.Date,
			Received:    r.Received,
			Sent:        r.Sent,
			Recorded:    r.SampleCount > 0,
			SampleCount: r.SampleCount,
		})
	}
	return out
}

func byteTotalsFrom(t usage.ByteTotals) byteTotals {
	return byteTotals{Received: t.Received, Sent: t.Sent, Total: t.Total}
}

func averageTotals(s usage.RangeSummary) byteTotals {
	if s.DaysRecorded <= 0 {
		return byteTotals{}
	}
	d := int64(s.DaysRecorded)
	return byteTotals{
		Received: s.Total.Received / d,
		Sent:     s.Total.Sent / d,
		Total:    s.Total.Total / d,
	}
}

func (s *Server) buildPeriod(now time.Time, start, end string, rows []storage.DailyRow, opening usage.OpeningBalance) periodDTO {
	summary := usage.Summarize(toDayTotals(rows), start, end, opening)
	p := periodDTO{
		Start:           start,
		End:             end,
		Delta:           byteTotalsFrom(summary.Delta),
		Opening:         byteTotalsFrom(summary.Opening),
		OpeningIncluded: summary.OpeningIncluded,
		Total:           byteTotalsFrom(summary.Total),
		DaysRecorded:    summary.DaysRecorded,
		DaysInRange:     summary.DaysInRange,
		AveragePerDay:   averageTotals(summary),
	}
	if summary.OpeningAt != "" {
		v := summary.OpeningAt
		p.OpeningRecordedAt = &v
	}
	return p
}

func (s *Server) periodFor(ctx context.Context, now time.Time, start, end string, opening usage.OpeningBalance) (periodDTO, error) {
	rows, err := s.store.DailyRange(ctx, start, end)
	if err != nil {
		return periodDTO{}, err
	}
	return s.buildPeriod(now, start, end, rows, opening), nil
}

func firstOfMonth(date time.Time) time.Time {
	return time.Date(date.Year(), date.Month(), 1, 0, 0, 0, 0, date.Location())
}

func lastOfMonth(date time.Time) time.Time {
	return time.Date(date.Year(), date.Month()+1, 0, 0, 0, 0, 0, date.Location())
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}
	now := s.now()
	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "ok",
		"version": s.version,
		"time":    s.fmtTime(now),
	})
}

func (s *Server) handleReady(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.store.Ping(ctx); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{
			"status":   "not_ready",
			"database": "error",
			"time":     s.fmtTime(s.now()),
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status":   "ready",
		"database": "ok",
		"time":     s.fmtTime(s.now()),
	})
}

type speedDTO struct {
	DownloadMbps float64 `json:"download_mbps"`
	UploadMbps   float64 `json:"upload_mbps"`
}

type statusResponse struct {
	Status                 string               `json:"status"`
	CollectorHealthy       bool                 `json:"collector_healthy"`
	CollectorState         string               `json:"collector_state"`
	Timezone               string               `json:"timezone"`
	Now                    string               `json:"now"`
	LocalDate              string               `json:"local_date"`
	LocalTime              string               `json:"local_time"`
	PollIntervalSeconds    float64              `json:"poll_interval_seconds"`
	Version                string               `json:"version"`
	HasData                bool                 `json:"has_data"`
	FirstRecordedAt        *string              `json:"first_recorded_at"`
	LastSampleAt           *string              `json:"last_sample_at"`
	LastSuccessAt          *string              `json:"last_success_at"`
	LastError              string               `json:"last_error"`
	LastErrorAt            *string              `json:"last_error_at"`
	ConsecutiveErrors      int                  `json:"consecutive_errors"`
	ResetCount             int                  `json:"reset_count"`
	WrapCount              int                  `json:"wrap_count"`
	OpeningBalance         openingDTO           `json:"opening_balance"`
	CurrentCounter         byteTotals           `json:"current_counter"`
	AccumulatedBeforeEpoch byteTotals           `json:"accumulated_before_current_epoch"`
	TotalAccumulated       byteTotals           `json:"total_accumulated"`
	LastDelta              byteTotals           `json:"last_delta"`
	LastIntervalSeconds    float64              `json:"last_interval_seconds"`
	LastIntervalSpeed      speedDTO             `json:"last_interval_speed"`
	Stale                  bool                 `json:"stale"`
	RecentEvents           []eventDTO           `json:"recent_events"`
	Quota                  *usage.QuotaEstimate `json:"quota,omitempty"`
}

type eventDTO struct {
	ID            int64  `json:"id"`
	Timestamp     string `json:"timestamp"`
	Type          string `json:"type"`
	Direction     string `json:"direction,omitempty"`
	Message       string `json:"message"`
	PreviousValue int64  `json:"previous_value,omitempty"`
	NewValue      int64  `json:"new_value,omitempty"`
	Delta         int64  `json:"delta,omitempty"`
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}
	now := s.now()
	state, err := s.store.State(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to read collector state")
		return
	}
	events, err := s.store.RecentEvents(r.Context(), 20)
	if err != nil {
		events = nil
	}
	local := now.In(s.loc)
	staleThreshold := 3 * s.currentPollInterval()
	if staleThreshold < 3*time.Minute {
		staleThreshold = 3 * time.Minute
	}
	stale := false
	if state.LastSampleAt != nil && now.Sub(*state.LastSampleAt) > staleThreshold {
		stale = true
	}
	collectorState := "ok"
	switch {
	case state.LastError != "":
		collectorState = "error"
	case !state.HasData():
		collectorState = "no_data"
	case stale:
		collectorState = "stale"
	}
	opening := s.openingBalance(state)
	openingOut := openingDTO{Known: opening.Has}
	if opening.Has {
		openingOut.RecordedAt = &opening.RecordedAt
		openingOut.RecordedDate = opening.RecordedDate
		openingOut.Received = opening.Received
		openingOut.Sent = opening.Sent
		openingOut.Total = opening.Received + opening.Sent
	}
	resp := statusResponse{
		Status:                 "ok",
		CollectorHealthy:       collectorState == "ok",
		CollectorState:         collectorState,
		Timezone:               s.tzName,
		Now:                    s.fmtTime(now),
		LocalDate:              local.Format(usage.DateLayout),
		LocalTime:              local.Format("15:04:05"),
		PollIntervalSeconds:    s.currentPollInterval().Seconds(),
		Version:                s.version,
		HasData:                state.HasData(),
		FirstRecordedAt:        s.fmtTimePtr(state.FirstRecordedAt),
		LastSampleAt:           s.fmtTimePtr(state.LastSampleAt),
		LastSuccessAt:          s.fmtTimePtr(state.LastSuccessAt),
		LastError:              state.LastError,
		LastErrorAt:            s.fmtTimePtr(state.LastErrorAt),
		ConsecutiveErrors:      state.ConsecutiveErrors,
		ResetCount:             state.ResetCount,
		WrapCount:              state.WrapCount,
		OpeningBalance:         openingOut,
		AccumulatedBeforeEpoch: byteTotals{Received: state.AccumulatedReceived, Sent: state.AccumulatedSent, Total: state.AccumulatedReceived + state.AccumulatedSent},
		Stale:                  stale,
	}
	var speed speedDTO
	if state.HasData() {
		resp.CurrentCounter = byteTotals{Received: state.LastReceived, Sent: state.LastSent, Total: state.LastReceived + state.LastSent}
		resp.TotalAccumulated = byteTotals{Received: state.TotalReceived(), Sent: state.TotalSent(), Total: state.Total()}
		resp.LastDelta = byteTotals{Received: state.LastDeltaReceived, Sent: state.LastDeltaSent, Total: state.LastDeltaReceived + state.LastDeltaSent}
		if state.LastIntervalMS > 0 {
			resp.LastIntervalSeconds = float64(state.LastIntervalMS) / 1000
			d := resp.LastIntervalSeconds
			speed.DownloadMbps = float64(state.LastDeltaReceived) * 8 / d / 1e6
			speed.UploadMbps = float64(state.LastDeltaSent) * 8 / d / 1e6
		}
	}
	if math.IsNaN(speed.DownloadMbps) || math.IsInf(speed.DownloadMbps, 0) {
		speed.DownloadMbps = 0
	}
	if math.IsNaN(speed.UploadMbps) || math.IsInf(speed.UploadMbps, 0) {
		speed.UploadMbps = 0
	}
	resp.LastIntervalSpeed = speed
	resp.RecentEvents = make([]eventDTO, 0, len(events))
	for _, ev := range events {
		resp.RecentEvents = append(resp.RecentEvents, eventDTO{
			ID:            ev.ID,
			Timestamp:     s.fmtTime(ev.Timestamp),
			Type:          ev.Type,
			Direction:     ev.Direction,
			Message:       ev.Message,
			PreviousValue: ev.PreviousValue,
			NewValue:      ev.NewValue,
			Delta:         ev.Delta,
		})
	}
	if st, err := s.store.Settings(r.Context()); err == nil {
		rows, err := s.store.DailyRange(r.Context(), "0000-01-01", "9999-12-31")
		if err == nil {
			qs := usage.QuotaSettings{Enabled: st.Enabled, TargetBytes: st.TargetBytes, ResetDay: st.ResetDay, Mode: st.Mode}
			if q, err := usage.CalculateQuota(now, s.loc, qs, toDayTotals(rows), opening); err == nil {
				resp.Quota = &q
			}
		}
	}
	writeJSON(w, http.StatusOK, resp)
}

type usageResponse struct {
	AsOf             string     `json:"as_of"`
	Timezone         string     `json:"timezone"`
	Start            string     `json:"start"`
	End              string     `json:"end"`
	Range            periodDTO  `json:"range"`
	OpeningIncluded  bool       `json:"opening_included"`
	Opening          openingDTO `json:"opening"`
	Today            periodDTO  `json:"today"`
	Month            periodDTO  `json:"month"`
	TotalAccumulated byteTotals `json:"total_accumulated"`
	FirstRecordedAt  *string    `json:"first_recorded_at"`
	DaysRecorded     int        `json:"days_recorded"`
	DaysInRange      int        `json:"days_in_range"`
	AveragePerDay    byteTotals `json:"average_per_day"`
	HasData          bool       `json:"has_data"`
}

func parseRangeParam(r *http.Request, require bool) (start, end string, err error) {
	q := r.URL.Query()
	start = strings.TrimSpace(q.Get("start"))
	end = strings.TrimSpace(q.Get("end"))
	if start == "" && end == "" {
		if require {
			return "", "", errors.New("start and end date are required (YYYY-MM-DD)")
		}
		return "", "", nil
	}
	if start == "" || end == "" {
		return "", "", errors.New("both start and end date are required")
	}
	if _, err := usage.ParseDate(start); err != nil {
		return "", "", err
	}
	if _, err := usage.ParseDate(end); err != nil {
		return "", "", err
	}
	if end < start {
		return "", "", errors.New("end date must not be before start date")
	}
	return start, end, nil
}

func validateRange(start, end string) error {
	if _, err := usage.ParseDate(start); err != nil {
		return err
	}
	if _, err := usage.ParseDate(end); err != nil {
		return err
	}
	if end < start {
		return errors.New("end date must not be before start date")
	}
	if usage.DaysInclusive(start, end) > maxDailyRangeDays {
		return fmt.Errorf("date range must not exceed %d days", maxDailyRangeDays)
	}
	return nil
}

func (s *Server) handleUsage(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}
	now := s.now()
	local := now.In(s.loc)
	today := local.Format(usage.DateLayout)
	start, end, err := parseRangeParam(r, false)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_date_range", err.Error())
		return
	}
	if start == "" {
		start, end = today, today
	}
	if err := validateRange(start, end); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_date_range", err.Error())
		return
	}
	state, err := s.store.State(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to read collector state")
		return
	}
	opening := s.openingBalance(state)
	rangePeriod, err := s.periodFor(r.Context(), now, start, end, opening)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to read usage")
		return
	}
	todayPeriod, err := s.periodFor(r.Context(), now, today, today, opening)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to read usage")
		return
	}
	monthStart := firstOfMonth(local).Format(usage.DateLayout)
	monthEnd := lastOfMonth(local).Format(usage.DateLayout)
	monthPeriod, err := s.periodFor(r.Context(), now, monthStart, monthEnd, opening)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to read usage")
		return
	}
	resp := usageResponse{
		AsOf:             s.fmtTime(now),
		Timezone:         s.tzName,
		Start:            start,
		End:              end,
		Range:            rangePeriod,
		OpeningIncluded:  rangePeriod.OpeningIncluded,
		Today:            todayPeriod,
		Month:            monthPeriod,
		TotalAccumulated: byteTotals{Received: state.TotalReceived(), Sent: state.TotalSent(), Total: state.Total()},
		FirstRecordedAt:  s.fmtTimePtr(state.FirstRecordedAt),
		DaysRecorded:     rangePeriod.DaysRecorded,
		DaysInRange:      rangePeriod.DaysInRange,
		AveragePerDay:    rangePeriod.AveragePerDay,
		HasData:          state.HasData(),
	}
	resp.Opening = openingDTO{Known: opening.Has}
	if opening.Has {
		resp.Opening.RecordedAt = &opening.RecordedAt
		resp.Opening.RecordedDate = opening.RecordedDate
		resp.Opening.Received = opening.Received
		resp.Opening.Sent = opening.Sent
		resp.Opening.Total = opening.Received + opening.Sent
	}
	writeJSON(w, http.StatusOK, resp)
}

type openingDayDTO struct {
	RecordedAt   string `json:"recorded_at"`
	RecordedDate string `json:"recorded_date"`
	Received     int64  `json:"received"`
	Sent         int64  `json:"sent"`
	Total        int64  `json:"total"`
}

type dailyEntry struct {
	Date                  string         `json:"date"`
	Recorded              bool           `json:"recorded"`
	Received              int64          `json:"received"`
	Sent                  int64          `json:"sent"`
	Total                 int64          `json:"total"`
	SampleCount           int64          `json:"sample_count"`
	IsOpeningDate         bool           `json:"is_opening_date"`
	Opening               *openingDayDTO `json:"opening,omitempty"`
	TotalIncludingOpening int64          `json:"total_including_opening"`
}

type dailyResponse struct {
	Start        string       `json:"start"`
	End          string       `json:"end"`
	Timezone     string       `json:"timezone"`
	DaysRecorded int          `json:"days_recorded"`
	Days         []dailyEntry `json:"days"`
}

func (s *Server) handleDaily(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}
	now := s.now()
	today := now.In(s.loc).Format(usage.DateLayout)
	start, end, err := parseRangeParam(r, false)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_date_range", err.Error())
		return
	}
	if start == "" {
		start, end = today, today
	}
	if err := validateRange(start, end); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_date_range", err.Error())
		return
	}
	rows, err := s.store.DailyRange(r.Context(), start, end)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to read daily usage")
		return
	}
	state, err := s.store.State(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to read collector state")
		return
	}
	opening := s.openingBalance(state)
	byDate := make(map[string]storage.DailyRow, len(rows))
	for _, row := range rows {
		byDate[row.Date] = row
	}
	days := make([]dailyEntry, 0, usage.DaysInclusive(start, end))
	daysRecorded := 0
	usage.EachDate(start, end, func(date string) {
		row, ok := byDate[date]
		entry := dailyEntry{Date: date}
		if ok {
			entry.Received = row.Received
			entry.Sent = row.Sent
			entry.Total = row.Received + row.Sent
			entry.SampleCount = row.SampleCount
			entry.Recorded = row.SampleCount > 0
		}
		entry.TotalIncludingOpening = entry.Total
		if opening.Has && opening.RecordedDate == date {
			entry.IsOpeningDate = true
			entry.Recorded = true
			if entry.SampleCount == 0 {
				entry.SampleCount = 1
			}
			entry.Opening = &openingDayDTO{
				RecordedAt:   opening.RecordedAt,
				RecordedDate: opening.RecordedDate,
				Received:     opening.Received,
				Sent:         opening.Sent,
				Total:        opening.Received + opening.Sent,
			}
			entry.TotalIncludingOpening += entry.Opening.Total
		}
		if entry.Recorded {
			daysRecorded++
		}
		days = append(days, entry)
	})
	writeJSON(w, http.StatusOK, dailyResponse{
		Start:        start,
		End:          end,
		Timezone:     s.tzName,
		DaysRecorded: daysRecorded,
		Days:         days,
	})
}

type hourlyEntry struct {
	Hour        int    `json:"hour"`
	Label       string `json:"label"`
	Recorded    bool   `json:"recorded"`
	Received    int64  `json:"received"`
	Sent        int64  `json:"sent"`
	Total       int64  `json:"total"`
	SampleCount int64  `json:"sample_count"`
}

type hourlyResponse struct {
	Date     string         `json:"date"`
	Timezone string         `json:"timezone"`
	Opening  *openingDayDTO `json:"opening,omitempty"`
	Hours    []hourlyEntry  `json:"hours"`
}

func (s *Server) handleHourly(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}
	now := s.now()
	date := strings.TrimSpace(r.URL.Query().Get("date"))
	if date == "" {
		date = now.In(s.loc).Format(usage.DateLayout)
	}
	if _, err := usage.ParseDate(date); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_date", err.Error())
		return
	}
	rows, err := s.store.HourlyDate(r.Context(), date)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to read hourly usage")
		return
	}
	byHour := make(map[int]storage.HourlyRow, len(rows))
	for _, row := range rows {
		byHour[row.Hour] = row
	}
	hours := make([]hourlyEntry, 24)
	for h := 0; h < 24; h++ {
		entry := hourlyEntry{Hour: h, Label: fmt.Sprintf("%02d:00", h)}
		if row, ok := byHour[h]; ok {
			entry.Received = row.Received
			entry.Sent = row.Sent
			entry.Total = row.Received + row.Sent
			entry.SampleCount = row.SampleCount
			entry.Recorded = row.SampleCount > 0
		}
		hours[h] = entry
	}
	resp := hourlyResponse{Date: date, Timezone: s.tzName, Hours: hours}
	if state, err := s.store.State(r.Context()); err == nil {
		opening := s.openingBalance(state)
		if opening.Has && opening.RecordedDate == date {
			resp.Opening = &openingDayDTO{
				RecordedAt:   opening.RecordedAt,
				RecordedDate: opening.RecordedDate,
				Received:     opening.Received,
				Sent:         opening.Sent,
				Total:        opening.Received + opening.Sent,
			}
		}
	}
	writeJSON(w, http.StatusOK, resp)
}

type monthEntry struct {
	Month                 string         `json:"month"`
	Start                 string         `json:"start"`
	End                   string         `json:"end"`
	Recorded              bool           `json:"recorded"`
	Received              int64          `json:"received"`
	Sent                  int64          `json:"sent"`
	Total                 int64          `json:"total"`
	Opening               *openingDayDTO `json:"opening,omitempty"`
	OpeningIncluded       bool           `json:"opening_included"`
	TotalIncludingOpening int64          `json:"total_including_opening"`
	DaysRecorded          int            `json:"days_recorded"`
	DaysInRange           int            `json:"days_in_range"`
	AveragePerDay         byteTotals     `json:"average_per_day"`
}

type monthlyResponse struct {
	Start    string       `json:"start"`
	End      string       `json:"end"`
	Timezone string       `json:"timezone"`
	Months   []monthEntry `json:"months"`
}

func monthBounds(month string) (string, string, error) {
	t, err := time.Parse("2006-01", month)
	if err != nil {
		return "", "", err
	}
	start := time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(t.Year(), t.Month()+1, 0, 0, 0, 0, 0, time.UTC)
	return start.Format(usage.DateLayout), end.Format(usage.DateLayout), nil
}

func nextMonth(month string) string {
	t, err := time.Parse("2006-01", month)
	if err != nil {
		return month
	}
	return time.Date(t.Year(), t.Month()+1, 1, 0, 0, 0, 0, time.UTC).Format("2006-01")
}

func (s *Server) handleMonthly(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}
	now := s.now()
	local := now.In(s.loc)
	today := local.Format(usage.DateLayout)
	start, end, err := parseRangeParam(r, false)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_date_range", err.Error())
		return
	}
	state, err := s.store.State(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to read collector state")
		return
	}
	if start == "" {
		opening := s.openingBalance(state)
		switch {
		case state.FirstRecordedAt != nil:
			start = usage.DateInLocation(*state.FirstRecordedAt, s.loc)
			if opening.Has && opening.RecordedDate < start {
				start = opening.RecordedDate
			}
		default:
			start = firstOfMonth(local).Format(usage.DateLayout)
		}
		end = today
	} else {
		if _, err := usage.ParseDate(start); err != nil {
			writeError(w, http.StatusBadRequest, "invalid_date_range", err.Error())
			return
		}
		if _, err := usage.ParseDate(end); err != nil {
			writeError(w, http.StatusBadRequest, "invalid_date_range", err.Error())
			return
		}
		if end < start {
			writeError(w, http.StatusBadRequest, "invalid_date_range", "end date must not be before start date")
			return
		}
		if usage.DaysInclusive(start, end) > maxMonthlyRangeDays {
			writeError(w, http.StatusBadRequest, "invalid_date_range", fmt.Sprintf("date range must not exceed %d days", maxMonthlyRangeDays))
			return
		}
	}
	if start > end {
		start = end
	}
	rows, err := s.store.DailyRange(r.Context(), start, end)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to read daily usage")
		return
	}
	opening := s.openingBalance(state)
	byMonth := make(map[string][]storage.DailyRow)
	for _, row := range rows {
		if len(row.Date) >= 7 {
			m := row.Date[:7]
			byMonth[m] = append(byMonth[m], row)
		}
	}
	months := []monthEntry{}
	for month := start[:7]; month <= end[:7]; month = nextMonth(month) {
		ms, me, err := monthBounds(month)
		if err != nil {
			continue
		}
		effectiveStart := ms
		if start > effectiveStart && start[:7] == month {
			effectiveStart = start
		}
		effectiveEnd := me
		if end < effectiveEnd && end[:7] == month {
			effectiveEnd = end
		}
		periodRows := byMonth[month]
		summary := usage.Summarize(toDayTotals(periodRows), effectiveStart, effectiveEnd, opening)
		entry := monthEntry{
			Month:                 month,
			Start:                 effectiveStart,
			End:                   effectiveEnd,
			Recorded:              summary.DaysRecorded > 0,
			Received:              summary.Delta.Received,
			Sent:                  summary.Delta.Sent,
			Total:                 summary.Delta.Total,
			OpeningIncluded:       summary.OpeningIncluded,
			TotalIncludingOpening: summary.Total.Total,
			DaysRecorded:          summary.DaysRecorded,
			DaysInRange:           summary.DaysInRange,
		}
		if summary.DaysRecorded > 0 {
			d := int64(summary.DaysRecorded)
			entry.AveragePerDay = byteTotals{
				Received: summary.Total.Received / d,
				Sent:     summary.Total.Sent / d,
				Total:    summary.Total.Total / d,
			}
		}
		if summary.OpeningIncluded && opening.Has {
			entry.Opening = &openingDayDTO{
				RecordedAt:   opening.RecordedAt,
				RecordedDate: opening.RecordedDate,
				Received:     opening.Received,
				Sent:         opening.Sent,
				Total:        opening.Received + opening.Sent,
			}
		}
		months = append(months, entry)
	}
	writeJSON(w, http.StatusOK, monthlyResponse{
		Start:    start,
		End:      end,
		Timezone: s.tzName,
		Months:   months,
	})
}

type settingsResponse struct {
	Enabled             bool    `json:"quota_enabled"`
	TargetBytes         int64   `json:"quota_target_bytes"`
	TargetGB            float64 `json:"quota_target_gb"`
	ResetDay            int     `json:"reset_day"`
	Mode                string  `json:"mode"`
	PollIntervalSeconds int     `json:"poll_interval_seconds"`
	UpdatedAt           *string `json:"updated_at,omitempty"`
}

func (s *Server) settingsDTO(st storage.Settings) settingsResponse {
	out := settingsResponse{
		Enabled:             st.Enabled,
		TargetBytes:         st.TargetBytes,
		TargetGB:            float64(st.TargetBytes) / usage.GB,
		ResetDay:            st.ResetDay,
		Mode:                usage.NormalizeMode(st.Mode),
		PollIntervalSeconds: st.PollIntervalSeconds,
		UpdatedAt:           s.fmtTimePtr(st.UpdatedAt),
	}
	return out
}

func (s *Server) handleSettings(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		st, err := s.store.Settings(r.Context())
		if err != nil {
			writeError(w, http.StatusInternalServerError, "internal_error", "failed to read settings")
			return
		}
		writeJSON(w, http.StatusOK, s.settingsDTO(st))
	case http.MethodPut:
		s.handleSettingsPut(w, r)
	default:
		w.Header().Set("Allow", "GET, PUT")
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
	}
}

type settingsRequest struct {
	Enabled             *bool    `json:"quota_enabled"`
	TargetBytes         *int64   `json:"quota_target_bytes"`
	TargetGB            *float64 `json:"quota_target_gb"`
	ResetDay            *int     `json:"reset_day"`
	Mode                *string  `json:"mode"`
	PollIntervalSeconds *int     `json:"poll_interval_seconds"`
}

func (s *Server) handleSettingsPut(w http.ResponseWriter, r *http.Request) {
	body := http.MaxBytesReader(w, r.Body, maxSettingsBody)
	defer body.Close()
	dec := json.NewDecoder(body)
	dec.DisallowUnknownFields()
	var req settingsRequest
	if err := dec.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid JSON body: "+err.Error())
		return
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		writeError(w, http.StatusBadRequest, "invalid_request", "request body must contain one JSON object")
		return
	}
	if req.TargetBytes != nil && req.TargetGB != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "provide either quota_target_bytes or quota_target_gb, not both")
		return
	}
	current, err := s.store.Settings(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to read settings")
		return
	}
	if req.Enabled != nil {
		current.Enabled = *req.Enabled
	}
	if req.ResetDay != nil {
		current.ResetDay = *req.ResetDay
	}
	if req.Mode != nil {
		mode := usage.NormalizeMode(strings.TrimSpace(*req.Mode))
		if !usage.ValidMode(mode) {
			writeError(w, http.StatusBadRequest, "invalid_request", "mode must be download or total")
			return
		}
		current.Mode = mode
	}
	if req.TargetBytes != nil {
		if *req.TargetBytes < 0 {
			writeError(w, http.StatusBadRequest, "invalid_request", "quota_target_bytes must not be negative")
			return
		}
		current.TargetBytes = *req.TargetBytes
	}
	if req.TargetGB != nil {
		gb := *req.TargetGB
		if math.IsNaN(gb) || math.IsInf(gb, 0) || gb < 0 {
			writeError(w, http.StatusBadRequest, "invalid_request", "quota_target_gb must be a non-negative number")
			return
		}
		if gb > 1_000_000 {
			writeError(w, http.StatusBadRequest, "invalid_request", "quota_target_gb is too large")
			return
		}
		current.TargetBytes = int64(math.Round(gb * usage.GB))
	}
	if req.PollIntervalSeconds != nil {
		if *req.PollIntervalSeconds < 10 || *req.PollIntervalSeconds > 3600 {
			writeError(w, http.StatusBadRequest, "invalid_settings", "poll_interval_seconds must be between 10 and 3600")
			return
		}
		current.PollIntervalSeconds = *req.PollIntervalSeconds
	}
	if err := storage.ValidateSettings(current); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_settings", err.Error())
		return
	}
	saved, err := s.store.SaveSettings(r.Context(), current, s.now())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to save settings")
		return
	}
	if req.PollIntervalSeconds != nil && s.pollIntervalUpdater != nil {
		s.pollIntervalUpdater(time.Duration(*req.PollIntervalSeconds) * time.Second)
	}
	writeJSON(w, http.StatusOK, s.settingsDTO(saved))
}

type quotaResponse struct {
	usage.QuotaEstimate
	AsOf       string `json:"as_of"`
	Timezone   string `json:"timezone"`
	Disclaimer string `json:"disclaimer"`
}

func (s *Server) handleQuota(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}
	now := s.now()
	st, err := s.store.Settings(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to read settings")
		return
	}
	settings := usage.QuotaSettings{Enabled: st.Enabled, TargetBytes: st.TargetBytes, ResetDay: st.ResetDay, Mode: st.Mode}
	start, end, err := usage.QuotaPeriod(now, s.loc, st.ResetDay)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	rows, err := s.store.DailyRange(r.Context(), start, end)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to read usage")
		return
	}
	state, err := s.store.State(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to read collector state")
		return
	}
	estimate, err := usage.CalculateQuota(now, s.loc, settings, toDayTotals(rows), s.openingBalance(state))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_settings", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, quotaResponse{
		QuotaEstimate: estimate,
		AsOf:          s.fmtTime(now),
		Timezone:      s.tzName,
		Disclaimer:    "Estimasi lokal dari counter router, bukan sisa kuota resmi penyedia.",
	})
}

func (s *Server) handleExportCSV(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}
	today := s.now().In(s.loc).Format(usage.DateLayout)
	start, end, err := parseRangeParam(r, false)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_date_range", err.Error())
		return
	}
	if start == "" {
		start, end = today, today
	}
	if err := validateRange(start, end); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_date_range", err.Error())
		return
	}
	rows, err := s.store.DailyRange(r.Context(), start, end)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to read daily usage")
		return
	}
	state, err := s.store.State(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to read collector state")
		return
	}
	opening := s.openingBalance(state)
	byDate := make(map[string]storage.DailyRow, len(rows))
	for _, row := range rows {
		byDate[row.Date] = row
	}
	var buf bytes.Buffer
	cw := csv.NewWriter(&buf)
	if err := cw.Write([]string{
		"date", "received_bytes", "sent_bytes", "total_bytes", "recorded", "sample_count",
		"opening_received_bytes", "opening_sent_bytes",
	}); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to write CSV")
		return
	}
	usage.EachDate(start, end, func(date string) {
		row, ok := byDate[date]
		var recorded = ok && row.SampleCount > 0
		var openRx, openSent int64
		if opening.Has && opening.RecordedDate == date {
			recorded = true
			openRx = opening.Received
			openSent = opening.Sent
		}
		_ = cw.Write([]string{
			date,
			strconv.FormatInt(row.Received, 10),
			strconv.FormatInt(row.Sent, 10),
			strconv.FormatInt(row.Received+row.Sent, 10),
			strconv.FormatBool(recorded),
			strconv.FormatInt(row.SampleCount, 10),
			strconv.FormatInt(openRx, 10),
			strconv.FormatInt(openSent, 10),
		})
	})
	cw.Flush()
	if err := cw.Error(); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to write CSV")
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="wanmeter-%s-%s.csv"`, start, end))
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(buf.Bytes())
}

func (s *Server) handleAPINotFound(w http.ResponseWriter, r *http.Request) {
	writeError(w, http.StatusNotFound, "not_found", "API endpoint not found")
}
