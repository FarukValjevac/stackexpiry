package cli

import (
	"fmt"
	"regexp"
	"strconv"
	"time"
)

var windowPattern = regexp.MustCompile(`^(\d+)([dwmy])$`)

// windowEnd returns the end of a lookahead window such as 30d, 8w, 6m or 1y counted from now, and the zero time
// for "all", which means no limit.
func windowEnd(window string, now time.Time) (time.Time, error) {
	if window == "all" {
		return time.Time{}, nil
	}
	m := windowPattern.FindStringSubmatch(window)
	if m == nil {
		return time.Time{}, fmt.Errorf("--lookahead %q: use a number and d, w, m or y (30d, 6m, 1y), or all", window)
	}
	n, err := strconv.Atoi(m[1])
	if err != nil {
		return time.Time{}, fmt.Errorf("--lookahead %q: %w", window, err)
	}
	today := now.Truncate(24 * time.Hour)
	switch m[2] {
	case "d":
		return today.AddDate(0, 0, n), nil
	case "w":
		return today.AddDate(0, 0, 7*n), nil
	case "m":
		return today.AddDate(0, n, 0), nil
	default:
		return today.AddDate(n, 0, 0), nil
	}
}
