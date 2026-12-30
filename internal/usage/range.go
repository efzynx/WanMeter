package usage

import (
	"fmt"
	"time"
)

const DateLayout = "2006-01-02"

// ParseDate parses a strict YYYY-MM-DD date.
func ParseDate(s string) (time.Time, error) {
	if len(s) != 10 {
		return time.Time{}, fmt.Errorf("invalid date %q: expected YYYY-MM-DD", s)
	}
	t, err := time.Parse(DateLayout, s)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid date %q: expected YYYY-MM-DD", s)
	}
	if t.Format(DateLayout) != s {
		return time.Time{}, fmt.Errorf("invalid date %q", s)
	}
	return t, nil
}

// MustDate parses a date or panics. Internal use only.
func MustDate(s string) time.Time {
	t, err := ParseDate(s)
	if err != nil {
		panic(err)
	}
	return t
}

// FormatDate formats a time as a local date string.
func FormatDate(t time.Time) string {
	return t.Format(DateLayout)
}

// DateInLocation returns the date string of t in loc.
func DateInLocation(t time.Time, loc *time.Location) string {
	if loc == nil {
		loc = time.UTC
	}
	return t.In(loc).Format(DateLayout)
}

// AddDays shifts a YYYY-MM-DD date by n days using calendar arithmetic.
func AddDays(date string, n int) string {
	t, err := ParseDate(date)
	if err != nil {
		return date
	}
	return t.AddDate(0, 0, n).Format(DateLayout)
}

// DaysInclusive returns the number of calendar days between start and end
// inclusive. It returns 0 if end < start.
func DaysInclusive(start, end string) int {
	a, err1 := ParseDate(start)
	b, err2 := ParseDate(end)
	if err1 != nil || err2 != nil {
		return 0
	}
	if b.Before(a) {
		return 0
	}
	return int(b.Sub(a).Hours()/24) + 1
}

// EachDate invokes fn for every date from start to end inclusive.
func EachDate(start, end string, fn func(date string)) {
	if DaysInclusive(start, end) <= 0 {
		return
	}
	for d := start; d <= end; d = AddDays(d, 1) {
		fn(d)
	}
}

// DayTotals is one day's aggregated delta usage.
type DayTotals struct {
	Date        string
	Received    int64
	Sent        int64
	Recorded    bool
	SampleCount int64
}

// OpeningBalance describes the first counter observation stored separately
// from per-day deltas.
type OpeningBalance struct {
	Has          bool
	RecordedDate string
	RecordedAt   string
	Received     int64
	Sent         int64
}

// ByteTotals holds raw byte totals.
type ByteTotals struct {
	Received int64 `json:"received"`
	Sent     int64 `json:"sent"`
	Total    int64 `json:"total"`
}

// RangeSummary is the calculated summary for an inclusive local date range.
type RangeSummary struct {
	Start           string
	End             string
	Delta           ByteTotals
	Opening         ByteTotals
	OpeningIncluded bool
	OpeningAt       string
	Total           ByteTotals
	DaysRecorded    int
	DaysInRange     int
	AveragePerDay   float64
	AverageBytes    struct {
		Received float64
		Sent     float64
		Total    float64
	}
}

// Summarize computes totals for an inclusive range. Opening balance is added
// only when its recorded date falls inside the range; later ranges show only
// deltas so the opening balance is never double counted.
func Summarize(days []DayTotals, start, end string, opening OpeningBalance) RangeSummary {
	s := RangeSummary{
		Start:       start,
		End:         end,
		DaysInRange: DaysInclusive(start, end),
	}
	for _, d := range days {
		if d.Date < start || d.Date > end {
			continue
		}
		s.Delta.Received += d.Received
		s.Delta.Sent += d.Sent
		if d.Recorded {
			s.DaysRecorded++
		}
	}
	s.Delta.Total = s.Delta.Received + s.Delta.Sent

	if opening.Has && opening.RecordedDate >= start && opening.RecordedDate <= end {
		s.OpeningIncluded = true
		s.OpeningAt = opening.RecordedAt
		s.Opening = ByteTotals{
			Received: opening.Received,
			Sent:     opening.Sent,
			Total:    opening.Received + opening.Sent,
		}
	}
	s.Total.Received = s.Delta.Received + s.Opening.Received
	s.Total.Sent = s.Delta.Sent + s.Opening.Sent
	s.Total.Total = s.Total.Received + s.Total.Sent
	if s.DaysRecorded > 0 {
		s.AveragePerDay = float64(s.Total.Total) / float64(s.DaysRecorded)
		s.AverageBytes.Received = float64(s.Total.Received) / float64(s.DaysRecorded)
		s.AverageBytes.Sent = float64(s.Total.Sent) / float64(s.DaysRecorded)
		s.AverageBytes.Total = s.AveragePerDay
	}
	return s
}
