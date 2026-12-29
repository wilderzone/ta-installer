// Package format turns values into text for people to read.
package format

import (
	"fmt"
	"math"
)

// Size renders a number of bytes with SI units.
func Size(bytes uint64) string {
	const unit = 1000
	const magnitudes = "kMGTPE"

	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}

	divisor, exponent := uint64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		divisor *= unit
		exponent++
	}

	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(divisor), magnitudes[exponent])
}

// Duration renders a number of seconds as a rough estimate in plain English.
// A second-accurate countdown on a large download would be false precision,
// and would spend the whole download flickering.
func Duration(seconds uint64) string {
	if seconds < 10 {
		return "a few seconds"
	}
	if rounded := (seconds + 2) / 5 * 5; seconds < 60 && rounded < 60 {
		return fmt.Sprintf("%d seconds", rounded)
	}
	// Rounding can carry a duration up into the next unit, so each threshold is checked
	// against the rounded figure rather than the raw one - "60 minutes" is nobody's idea
	// of an estimate.
	minutes := (seconds + 30) / 60
	if minutes < 2 {
		return "1 minute"
	}
	if minutes < 60 {
		return fmt.Sprintf("%d minutes", minutes)
	}
	hours := float64(seconds) / (60 * 60)
	rounded := math.Round(hours * 10) / 10
	if rounded == 1 {
		return "1 hour"
	}
	if rounded < 10 {
		return fmt.Sprintf("%g hours", rounded)
	}
	return fmt.Sprintf("%.0f hours", hours)
}

// Plural returns the word that suits the count.
func Plural(count int, singular string, plural string) string {
	if count == 1 {
		return singular
	}
	return plural
}
