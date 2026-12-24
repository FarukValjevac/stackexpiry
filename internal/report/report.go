// Package report turns scan results into output for people.
package report

import (
	"fmt"
	"io"
	"slices"
	"strings"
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

// row is one result as the columns of the text and Markdown tables.
type row struct{ end, status, uses, found, where, confidence, fix string }

// rows turns results into table rows and lists each product's source once, in order of first use.
func rows(results []match.Result, now time.Time) (rs []row, sources [][2]string) {
	for _, r := range results {
		uses, end, confidence := r.Label+" "+r.Cycle, r.EOL.String(), string(r.Confidence)
		switch {
		case r.Cycle == "":
			uses, end, confidence = r.Label, "unknown", r.Note
		case r.EOL.IsZero():
			end = "not announced" // the cycle is supported and the source sets no end yet
		}
		rs = append(rs, row{end, Status(r.EOL, now), uses, r.Value, fmt.Sprintf("%s:%d", r.File, r.Line), confidence, r.Fix})
		if src := [2]string{r.Label, r.Source}; r.Source != "" && !slices.Contains(sources, src) {
			sources = append(sources, src)
		}
	}
	return rs, sources
}

// Text writes results as a table, in the order given, then the source of every date.
func Text(w io.Writer, results []match.Result, now time.Time) error {
	if len(results) == 0 {
		_, err := fmt.Fprintln(w, "No runtime versions found.")
		return err
	}
	rs, sources := rows(results, now)
	lines, err := table(rs)
	if err != nil {
		return err
	}
	fmt.Fprintln(w, lines[0])
	for i, r := range rs {
		fmt.Fprintln(w, lines[i+1])
		if r.fix != "" {
			fmt.Fprintln(w, "  fix: "+r.fix)
		}
	}
	return writeSources(w, sources, Style{})
}

// table aligns the columns and returns the header line, then one line per row. The fix is left out: it goes under its
// row once the columns are aligned, because a line without tabs would end the column block.
func table(rs []row) ([]string, error) {
	var b strings.Builder
	tw := tabwriter.NewWriter(&b, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "End of life\tStatus\tUses\tFound\tWhere\tConfidence")
	for _, r := range rs {
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\n", r.end, r.status, r.uses, r.found, r.where, r.confidence)
	}
	err := tw.Flush()
	return strings.Split(b.String(), "\n"), err
}

func writeSources(w io.Writer, sources [][2]string, style Style) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	if len(sources) > 0 {
		fmt.Fprintln(tw, "\n"+style.Bold("Sources:"))
		for _, s := range sources {
			fmt.Fprintln(tw, "  "+s[0]+"\t"+style.Dim(s[1]))
		}
	}
	return tw.Flush()
}

// Markdown writes results as a Markdown table, in the order given, then the source of every date as a list.
func Markdown(w io.Writer, results []match.Result, now time.Time) error {
	if len(results) == 0 {
		_, err := fmt.Fprintln(w, "No runtime versions found.")
		return err
	}
	rs, sources := rows(results, now)
	cell := strings.NewReplacer("|", "\\|", "\n", " ")
	fmt.Fprintln(w, "| End of life | Status | Uses | Found | Where | Confidence | Fix |")
	fmt.Fprintln(w, "| --- | --- | --- | --- | --- | --- | --- |")
	for _, r := range rs {
		fmt.Fprintf(w, "| %s | %s | %s | `%s` | `%s` | %s | %s |\n", r.end, r.status, cell.Replace(r.uses),
			strings.ReplaceAll(r.found, "`", "'"), r.where, cell.Replace(r.confidence), cell.Replace(r.fix))
	}
	if len(sources) > 0 {
		fmt.Fprint(w, "\nSources:\n\n")
		for _, s := range sources {
			fmt.Fprintf(w, "- %s: <%s>\n", s[0], s[1])
		}
	}
	return nil
}
