package usage

import (
	"testing"
	"time"
)

func TestFormatBytesIndonesian(t *testing.T) {
	cases := []struct {
		in   int64
		want string
	}{
		{0, "0 B"},
		{500, "500 B"},
		{999, "999 B"},
		{1000, "1 KB"},
		{11_000_000, "11 MB"},
		{16_500_000, "16,5 MB"},
		{5_000_000_000, "5 GB"},
		{5_604_000_000, "5,6 GB"},
		{1_000_000_000_000, "1 TB"},
		{1_250_000_000_000, "1,25 TB"},
		{999_999, "1 MB"},
		{999_999_999, "1 GB"},
		{1_234_567_890_123, "1,23 TB"},
	}
	for _, tc := range cases {
		if got := FormatBytes(tc.in); got != tc.want {
			t.Errorf("FormatBytes(%d) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestFormatMbpsAndPercent(t *testing.T) {
	if got := FormatMbps(12.345); got != "12,35" {
		t.Errorf("FormatMbps = %q", got)
	}
	if got := FormatPercent(80.25); got != "80,3" {
		t.Errorf("FormatPercent = %q", got)
	}
	if got := FormatMbps(0); got != "0" {
		t.Errorf("FormatMbps(0) = %q", got)
	}
}

func TestSummarizeOpeningIncludedOnlyInItsRange(t *testing.T) {
	days := []DayTotals{
		{Date: "2026-12-10", Received: 100, Sent: 50, Recorded: true},
		{Date: "2026-12-11", Received: 200, Sent: 100, Recorded: true},
	}
	opening := OpeningBalance{
		Has:          true,
		RecordedDate: "2026-12-10",
		RecordedAt:   "2026-12-10T08:00:00+07:00",
		Received:     3904,
		Sent:         1700,
	}
	// Range including opening date.
	s1 := Summarize(days, "2026-12-10", "2026-12-11", opening)
	if !s1.OpeningIncluded {
		t.Fatal("opening should be included on its recorded date")
	}
	if s1.Total.Received != 3904+100+200 || s1.Total.Sent != 1700+50+100 {
		t.Fatalf("unexpected total %+v", s1.Total)
	}
	if s1.DaysRecorded != 2 || s1.DaysInRange != 2 {
		t.Fatalf("unexpected day counts %d/%d", s1.DaysRecorded, s1.DaysInRange)
	}
	// Range after opening date must not double count opening.
	s2 := Summarize(days, "2026-12-11", "2026-12-11", opening)
	if s2.OpeningIncluded {
		t.Fatal("opening must not be included after its recorded date")
	}
	if s2.Total.Received != 200 || s2.Total.Sent != 100 {
		t.Fatalf("unexpected delta-only total %+v", s2.Total)
	}
	if s2.DaysRecorded != 1 || s2.DaysInRange != 1 {
		t.Fatalf("unexpected day counts %d/%d", s2.DaysRecorded, s2.DaysInRange)
	}
	if s2.AveragePerDay != 300 {
		t.Fatalf("average = %v, want 300", s2.AveragePerDay)
	}
}

func TestSummarizeAverageUsesRecordedDaysOnly(t *testing.T) {
	days := []DayTotals{
		{Date: "2026-12-28", Received: 1000, Sent: 0, Recorded: true},
		{Date: "2026-12-30", Received: 3000, Sent: 1000, Recorded: true},
	}
	s := Summarize(days, "2026-12-01", "2026-12-31", OpeningBalance{})
	if s.DaysRecorded != 2 || s.DaysInRange != 31 {
		t.Fatalf("days recorded/in range = %d/%d, want 2/31", s.DaysRecorded, s.DaysInRange)
	}
	if s.AveragePerDay != 2500 {
		t.Fatalf("average = %v, want 2500", s.AveragePerDay)
	}
}

func TestQuotaPeriodResetDayNotOne(t *testing.T) {
	loc, _ := time.LoadLocation("Asia/Jakarta")
	// Before reset day in December: period starts 15 November.
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, loc)
	start, end, err := QuotaPeriod(now, loc, 15)
	if err != nil {
		t.Fatal(err)
	}
	if start != "2026-11-15" || end != "2026-12-14" {
		t.Fatalf("period = %s..%s", start, end)
	}
	// On reset day: new period starts today.
	now = time.Date(2026, 12, 15, 0, 0, 0, 0, loc)
	start, end, err = QuotaPeriod(now, loc, 15)
	if err != nil {
		t.Fatal(err)
	}
	if start != "2026-12-15" || end != "2027-01-14" {
		t.Fatalf("period = %s..%s", start, end)
	}
	// Year boundary with reset day 5, January 3 -> Dec 5..Jan 4.
	now = time.Date(2027, 1, 3, 8, 0, 0, 0, loc)
	start, end, err = QuotaPeriod(now, loc, 5)
	if err != nil {
		t.Fatal(err)
	}
	if start != "2026-12-05" || end != "2027-01-04" {
		t.Fatalf("period = %s..%s", start, end)
	}
	if _, _, err := QuotaPeriod(now, loc, 29); err == nil {
		t.Fatal("expected error for reset day 29")
	}
}

func TestCalculateQuotaModesAndWarnings(t *testing.T) {
	loc, _ := time.LoadLocation("Asia/Jakarta")
	now := time.Date(2026, 12, 20, 10, 0, 0, 0, loc)
	days := []DayTotals{
		{Date: "2026-12-15", Received: 4_000_000_000, Sent: 1_000_000_000, Recorded: true},
		{Date: "2026-12-16", Received: 4_000_000_000, Sent: 1_000_000_000, Recorded: true},
	}
	settings := QuotaSettings{Enabled: true, TargetBytes: 10_000_000_000, ResetDay: 15, Mode: "total"}
	est, err := CalculateQuota(now, loc, settings, days, OpeningBalance{})
	if err != nil {
		t.Fatal(err)
	}
	if est.PeriodStart != "2026-12-15" || est.PeriodEnd != "2027-01-14" {
		t.Fatalf("period %s..%s", est.PeriodStart, est.PeriodEnd)
	}
	if est.UsedBytes != 10_000_000_000 {
		t.Fatalf("used = %d", est.UsedBytes)
	}
	if est.Percent != 100 || est.WarningLevel != "exceeded" || est.RemainingBytes != 0 {
		t.Fatalf("warning/percent/remaining = %s %v %d", est.WarningLevel, est.Percent, est.RemainingBytes)
	}
	if est.AveragePerDay != 5_000_000_000 || est.ProjectedBytes != 5_000_000_000*31 {
		t.Fatalf("avg/projection = %d/%d", est.AveragePerDay, est.ProjectedBytes)
	}
	if est.DaysRecorded != 2 || est.DaysInPeriod != 31 {
		t.Fatalf("days = %d/%d", est.DaysRecorded, est.DaysInPeriod)
	}

	// Download-only mode ignores upload.
	settings.Mode = "download"
	settings.TargetBytes = 10_000_000_000
	est, err = CalculateQuota(now, loc, settings, days, OpeningBalance{})
	if err != nil {
		t.Fatal(err)
	}
	if est.UsedBytes != 8_000_000_000 || est.Percent != 80 || est.WarningLevel != "warning80" {
		t.Fatalf("download mode used=%d pct=%v level=%s", est.UsedBytes, est.Percent, est.WarningLevel)
	}

	// 90% warning.
	settings.Mode = "total"
	settings.TargetBytes = 11_000_000_000
	est, err = CalculateQuota(now, loc, settings, days, OpeningBalance{})
	if err != nil {
		t.Fatal(err)
	}
	if est.Percent != 90.9 || est.WarningLevel != "warning90" {
		t.Fatalf("expected warning90, got %v %s", est.Percent, est.WarningLevel)
	}

	// Opening balance on reset day counts in quota period.
	opening := OpeningBalance{Has: true, RecordedDate: "2026-12-15", Received: 8_000_000_000, Sent: 0}
	settings.Mode = "total"
	settings.TargetBytes = 30_000_000_000
	est, err = CalculateQuota(now, loc, settings, days, opening)
	if err != nil {
		t.Fatal(err)
	}
	if !est.OpeningIncluded || est.UsedBytes != 18_000_000_000 {
		t.Fatalf("opening in quota: included=%v used=%d", est.OpeningIncluded, est.UsedBytes)
	}
	if est.WarningLevel != "ok" {
		t.Fatalf("warning = %s, want ok", est.WarningLevel)
	}
}

func TestDateHelpers(t *testing.T) {
	if got := AddDays("2026-12-31", 1); got != "2027-01-01" {
		t.Fatalf("AddDays = %s", got)
	}
	if got := DaysInclusive("2026-12-30", "2026-12-31"); got != 2 {
		t.Fatalf("DaysInclusive = %d", got)
	}
	if got := DaysInclusive("2026-12-31", "2026-12-30"); got != 0 {
		t.Fatalf("DaysInclusive reverse = %d", got)
	}
	if _, err := ParseDate("2026-13-01"); err == nil {
		t.Fatal("expected invalid date error")
	}
	if _, err := ParseDate("2026-1-1"); err == nil {
		t.Fatal("expected strict date error")
	}
}
