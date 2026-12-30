package usage

import (
	"fmt"
	"math"
	"time"
)

const (
	QuotaModeDownload = "download"
	QuotaModeTotal    = "total"
)

// QuotaSettings are the user-configurable quota parameters.
type QuotaSettings struct {
	Enabled     bool   `json:"quota_enabled"`
	TargetBytes int64  `json:"quota_target_bytes"`
	ResetDay    int    `json:"reset_day"`
	Mode        string `json:"mode"`
}

// ValidMode reports whether mode is supported by quota calculations.
func ValidMode(mode string) bool {
	return mode == QuotaModeDownload || mode == QuotaModeTotal
}

// NormalizeMode accepts a couple of natural aliases for the total mode.
func NormalizeMode(mode string) string {
	switch mode {
	case "download":
		return QuotaModeDownload
	case "total", "download_upload", "download+upload", "download_plus_upload", "":
		return QuotaModeTotal
	default:
		return mode
	}
}

// QuotaPeriod returns the inclusive local date range of the quota period that
// contains now. resetDay must be between 1 and 28.
func QuotaPeriod(now time.Time, loc *time.Location, resetDay int) (start, end string, err error) {
	if resetDay < 1 || resetDay > 28 {
		return "", "", fmt.Errorf("reset day must be between 1 and 28")
	}
	if loc == nil {
		loc = time.UTC
	}
	local := now.In(loc)
	year, month, day := local.Date()
	var sy, sm int
	var startTime time.Time
	if day >= resetDay {
		startTime = time.Date(year, month, resetDay, 0, 0, 0, 0, loc)
	} else {
		startTime = time.Date(year, month-1, resetDay, 0, 0, 0, 0, loc)
	}
	sy, sm = startTime.Year(), int(startTime.Month())
	next := time.Date(sy, time.Month(sm)+1, resetDay, 0, 0, 0, 0, loc)
	start = startTime.Format(DateLayout)
	end = next.AddDate(0, 0, -1).Format(DateLayout)
	return start, end, nil
}

// QuotaEstimate is the estimated quota usage for the current quota period.
// It is a local estimate from router counters, not official provider quota.
type QuotaEstimate struct {
	Enabled         bool       `json:"enabled"`
	TargetBytes     int64      `json:"quota_target_bytes"`
	TargetGB        float64    `json:"quota_target_gb"`
	ResetDay        int        `json:"reset_day"`
	Mode            string     `json:"mode"`
	PeriodStart     string     `json:"period_start"`
	PeriodEnd       string     `json:"period_end"`
	ReceivedBytes   int64      `json:"received_bytes"`
	SentBytes       int64      `json:"sent_bytes"`
	TotalBytes      int64      `json:"total_bytes"`
	UsedBytes       int64      `json:"used_bytes"`
	RemainingBytes  int64      `json:"remaining_bytes"`
	Percent         float64    `json:"percent"`
	AveragePerDay   int64      `json:"average_per_day"`
	ProjectedBytes  int64      `json:"projected_bytes"`
	DaysRecorded    int        `json:"days_recorded"`
	DaysInPeriod    int        `json:"days_in_period"`
	WarningLevel    string     `json:"warning_level"`
	OpeningIncluded bool       `json:"opening_included"`
	OpeningBytes    ByteTotals `json:"opening_bytes"`
}

// CalculateQuota builds a quota estimate from period summary and settings.
func CalculateQuota(now time.Time, loc *time.Location, settings QuotaSettings, days []DayTotals, opening OpeningBalance) (QuotaEstimate, error) {
	resetDay := settings.ResetDay
	if resetDay == 0 {
		resetDay = 1
	}
	if !ValidMode(NormalizeMode(settings.Mode)) {
		return QuotaEstimate{}, fmt.Errorf("invalid quota mode %q", settings.Mode)
	}
	start, end, err := QuotaPeriod(now, loc, resetDay)
	if err != nil {
		return QuotaEstimate{}, err
	}
	summary := Summarize(days, start, end, opening)
	used := summary.Total.Total
	if NormalizeMode(settings.Mode) == QuotaModeDownload {
		used = summary.Total.Received
	}
	est := QuotaEstimate{
		Enabled:         settings.Enabled,
		TargetBytes:     settings.TargetBytes,
		TargetGB:        float64(settings.TargetBytes) / GB,
		ResetDay:        resetDay,
		Mode:            NormalizeMode(settings.Mode),
		PeriodStart:     start,
		PeriodEnd:       end,
		ReceivedBytes:   summary.Total.Received,
		SentBytes:       summary.Total.Sent,
		TotalBytes:      summary.Total.Total,
		UsedBytes:       used,
		DaysRecorded:    summary.DaysRecorded,
		DaysInPeriod:    summary.DaysInRange,
		OpeningIncluded: summary.OpeningIncluded,
		OpeningBytes:    summary.Opening,
	}
	if est.DaysRecorded > 0 {
		est.AveragePerDay = used / int64(est.DaysRecorded)
		projected := float64(est.AveragePerDay) * float64(est.DaysInPeriod)
		if projected > float64(math.MaxInt64) {
			est.ProjectedBytes = math.MaxInt64
		} else {
			est.ProjectedBytes = int64(projected)
		}
	}
	if settings.TargetBytes > 0 {
		est.Percent = math.Round(float64(used)/float64(settings.TargetBytes)*1000) / 10
		est.RemainingBytes = settings.TargetBytes - used
		if est.RemainingBytes < 0 {
			est.RemainingBytes = 0
		}
	}
	switch {
	case settings.TargetBytes > 0 && used >= settings.TargetBytes:
		est.WarningLevel = "exceeded"
	case est.Percent >= 90:
		est.WarningLevel = "warning90"
	case est.Percent >= 80:
		est.WarningLevel = "warning80"
	default:
		est.WarningLevel = "ok"
	}
	return est, nil
}
