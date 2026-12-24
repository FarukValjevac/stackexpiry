package cli

import (
	"bytes"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/FarukValjevac/stackexpiry/internal/eol"
	"github.com/FarukValjevac/stackexpiry/internal/match"
	"github.com/FarukValjevac/stackexpiry/internal/report"
)

// The summary counts the rows and the versions the window hides, and the closing sentence stays the last line.
func TestWriteStyled(t *testing.T) {
	now = func() time.Time { return time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC) }
	until := time.Date(2027, 12, 6, 0, 0, 0, 0, time.UTC)
	ended := match.Result{Label: "Go", Cycle: "1.24", EOL: eol.Date{Time: time.Date(2026, 2, 10, 0, 0, 0, 0, time.UTC)}}
	later := []match.Result{
		{Label: "Go", Cycle: "1.26", EOL: eol.Date{Time: time.Date(2028, 2, 10, 0, 0, 0, 0, time.UTC)}},
		{Label: "Go", Cycle: "1.27"},
	}
	style := report.Style{On: true}
	text := func(w io.Writer, results []match.Result, now time.Time) error {
		return style.Text(w, results, until, now)
	}
	closing := "\n2 more versions end after 2027-12-06 or have no end date announced; --lookahead all lists them.\n"
	hidden := "  \x1b[32m✓ Later         1\x1b[0m\n    No date       1\n" + closing
	for _, tt := range []struct {
		name          string
		shown         []match.Result
		prefix, count string
	}{
		{"rows and hidden versions", []match.Result{ended}, "  \x1b[1mEnd of life", "  \x1b[1;31m✗ Ended         1\x1b[0m\n"},
		{"only hidden versions", nil, "Nothing ends by 2027-12-06.\n\n─", "\x1b[1mSummary\x1b[0m\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			if err := write(&out, tt.shown, later, until, style, text); err != nil {
				t.Fatal(err)
			}
			if got := out.String(); !strings.HasPrefix(got, tt.prefix) || !strings.HasSuffix(got, tt.count+hidden) {
				t.Errorf("got:\n%q\nwant it to start with %q and end with:\n%q", got, tt.prefix, tt.count+hidden)
			}
		})
	}
}
