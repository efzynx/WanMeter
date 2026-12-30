// Package usage contains display formatting, date range helpers and quota
// calculations that are shared by the API and the embedded dashboard.
package usage

import (
	"math"
	"strconv"
	"strings"
)

const (
	KB = 1000
	MB = 1000 * KB
	GB = 1000 * MB
	TB = 1000 * GB
)

var units = []string{"B", "KB", "MB", "GB", "TB"}

// FormatBytes formats a byte count using decimal units (1000) and Indonesian
// decimal comma. Examples: 500 B, 11 MB, 16,5 MB, 5,6 GB, 1,25 TB.
func FormatBytes(n int64) string {
	if n <= 0 {
		return "0 B"
	}
	if n < KB {
		return strconv.FormatInt(n, 10) + " B"
	}
	value := float64(n)
	unit := 0
	for value >= KB && unit < len(units)-1 {
		value /= KB
		unit++
	}
	// Round to at most two decimals. If rounding reaches 1000, promote unit.
	rounded := math.Round(value*100) / 100
	for rounded >= 1000 && unit < len(units)-1 {
		rounded /= 1000
		unit++
	}
	return formatIDFloat(rounded, 2) + " " + units[unit]
}

// FormatMbps formats a speed in Mbps with Indonesian decimal comma.
func FormatMbps(v float64) string {
	if math.IsNaN(v) || math.IsInf(v, 0) || v <= 0 {
		return "0"
	}
	return formatIDFloat(math.Round(v*100)/100, 2)
}

// FormatPercent formats a percentage with Indonesian decimal comma.
func FormatPercent(v float64) string {
	if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
		return "0"
	}
	return formatIDFloat(math.Round(v*10)/10, 1)
}

func formatIDFloat(v float64, decimals int) string {
	s := strconv.FormatFloat(v, 'f', decimals, 64)
	if strings.Contains(s, ".") {
		s = strings.TrimRight(s, "0")
		s = strings.TrimRight(s, ".")
	}
	if s == "" || s == "-0" {
		s = "0"
	}
	return strings.Replace(s, ".", ",", 1)
}
