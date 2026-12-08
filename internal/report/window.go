package report

import (
	"fmt"
	"io"
	"time"

	"github.com/FarukValjevac/stackexpiry/internal/match"
)

// Window splits results at until: shown are the rows that ended or end by until, and rows without a matched release
// cycle, which need a look whatever the date; later are the rows that end after until or have no date yet.
func Window(results []match.Result, until time.Time) (shown, later []match.Result) {
	for _, r := range results {
		if r.Cycle != "" && (r.EOL.IsZero() || r.EOL.After(until)) {
			later = append(later, r)
			continue
		}
		shown = append(shown, r)
	}
	return shown, later
}

// Due reports whether any result has ended or ends by its date, as opposed to rows without a date or a match.
func Due(results []match.Result) bool {
	for _, r := range results {
		if r.Cycle != "" && !r.EOL.IsZero() {
			return true
		}
	}
	return false
}

// Later writes one line about the rows Window left out, or nothing when there are none.
func Later(w io.Writer, later int, until time.Time) error {
	if later == 0 {
		return nil
	}
	line := fmt.Sprintf("%d more versions end after %s or have no end date announced", later, until.Format(time.DateOnly))
	if later == 1 {
		line = fmt.Sprintf("1 more version ends after %s or has no end date announced", until.Format(time.DateOnly))
	}
	_, err := fmt.Fprintf(w, "\n%s; --lookahead all lists them.\n", line)
	return err
}
