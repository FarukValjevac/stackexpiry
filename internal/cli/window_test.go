package cli

import (
	"testing"
	"time"
)

func TestWindowEnd(t *testing.T) {
	now := time.Date(2026, 12, 6, 15, 30, 0, 0, time.UTC)
	for window, want := range map[string]string{
		"30d": "2027-01-05", "8w": "2027-01-31", "6m": "2027-06-06", "1y": "2027-12-06", "0d": "2026-12-06",
	} {
		got, err := windowEnd(window, now)
		if err != nil || got.Format(time.DateOnly) != want {
			t.Errorf("windowEnd(%q) = %v, %v; want %s", window, got, err, want)
		}
	}
	if got, err := windowEnd("all", now); err != nil || !got.IsZero() {
		t.Errorf("windowEnd(all) = %v, %v; want zero time", got, err)
	}
	for _, bad := range []string{"", "1", "y", "1h", "-1y", "1.5y", "1 y", "99999999999999999999d"} {
		if _, err := windowEnd(bad, now); err == nil {
			t.Errorf("windowEnd(%q) gave no error", bad)
		}
	}
}
