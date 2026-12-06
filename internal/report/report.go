// Package report turns scan results into output for people.
package report

import (
	"fmt"
	"io"
	"slices"
	"text/tabwriter"
	"time"

	"github.com/FarukValjevac/stackexpiry/internal/eol"
	"github.com/FarukValjevac/stackexpiry/internal/match"
)

// Status says whether an end-of-life date has passed on the day of now, and if not, how many days are left.
// It is empty for a zero date.
func Status(d eol.Date, now time.Time) string {
	if d.IsZero() {
		return ""
	}
	today := now.Truncate(24 * time.Hour)
	if !d.After(today) {
		return "ended"
	}
	if days := int(d.Sub(today).Hours() / 24); days != 1 {
		return fmt.Sprintf("in %d days", days)
	}
	return "in 1 day"
}

// Text writes results as a table, in the order given, then the source of every date.
func Text(w io.Writer, results []match.Result, now time.Time) error {
	if len(results) == 0 {
		_, err := fmt.Fprintln(w, "No runtime versions found.")
		return err
	}
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "End of life\tStatus\tUses\tFound\tWhere\tConfidence")
	var sources []string
	for _, r := range results {
		uses, end, confidence := r.Label+" "+r.Cycle, r.EOL.String(), string(r.Confidence)
		switch {
		case r.Cycle == "":
			uses, end, confidence = r.Label, "unknown", r.Note
		case r.EOL.IsZero():
			end = "no date yet" // the cycle is supported and the source sets no end yet
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s:%d\t%s\n", end, Status(r.EOL, now), uses, r.Value, r.File, r.Line, confidence)
		if r.Source != "" && !slices.Contains(sources, r.Label+"\t"+r.Source) {
			sources = append(sources, r.Label+"\t"+r.Source)
		}
	}
	if len(sources) > 0 {
		fmt.Fprintln(tw, "\nSources:")
		for _, s := range sources {
			fmt.Fprintln(tw, "  "+s)
		}
	}
	return tw.Flush()
}
