package joint

import (
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/FarukValjevac/stackexpiry/internal/report"
)

// Markdown writes the report: due now, the timeline up to until (zero for no limit), then a table per system.
func (r Report) Markdown(w io.Writer, until time.Time) error {
	cell := strings.NewReplacer("|", "\\|", "\n", " ")
	var b strings.Builder
	b.WriteString("# What is affected, by when, what to do\n\n")
	fmt.Fprintf(&b, "Generated %s from:\n\n", r.Generated.Format(time.DateOnly))
	for _, in := range r.Inputs {
		fmt.Fprintf(&b, "- `%s`: %s %s\n", in.Name, in.Tool, in.Version)
	}

	if len(r.Now) > 0 {
		b.WriteString("\n## Due now\n\nNeeds action and has no published date: recorded traffic or keys are exposed today.\n\n")
		b.WriteString("| Severity | System | Finding | Where | Fix |\n| --- | --- | --- | --- | --- |\n")
		for _, n := range r.Now {
			fmt.Fprintf(&b, "| %s | %s | %s | %s | %s |\n", n.Severity, cell.Replace(n.System), cell.Replace(n.What),
				code(n.Where), cell.Replace(n.Fix))
		}
	}

	b.WriteString("\n## Timeline\n")
	later := 0
	for _, d := range r.Timeline {
		if !until.IsZero() && d.Date.After(until) {
			later++
			continue
		}
		what := d.Kind
		if d.Certainty != "" {
			what += " (" + d.Certainty + ")"
		}
		fmt.Fprintf(&b, "\n### %s: %s\n\n%s, %s, %d %s.\n\n", d.Date, d.Title, strings.ToUpper(what[:1])+what[1:], report.Status(d.Date, r.Generated),
			len(d.Hits), plural(len(d.Hits), "place", "places"))
		fmt.Fprintf(&b, "Fix: %s  \nSource: <%s>%s\n\n", d.Fix, d.Source, Verified(d.Verified))
		for _, h := range d.Hits {
			fmt.Fprintf(&b, "- %s: %s\n", h.System, strings.TrimSpace(h.What+" "+code(h.Where)))
		}
	}
	if len(r.Timeline) == 0 {
		b.WriteString("\nNo dated deadline applies.\n")
	}
	if later > 0 {
		fmt.Fprintf(&b, "\n%d more %s after %s.\n", later, plural(later, "deadline", "deadlines"), until.Format(time.DateOnly))
	}

	if len(r.Unknown) > 0 {
		b.WriteString("\n## Deadlines missing from stackexpiry's copy\n\npq-readiness names deadlines this stackexpiry " +
			"does not know yet. Update stackexpiry, or run `stackexpiry deadlines crypto` to see which it has.\n\n")
		ids := make([]string, 0, len(r.Unknown))
		for id := range r.Unknown {
			ids = append(ids, id)
		}
		slices.Sort(ids)
		for _, id := range ids {
			for _, h := range r.Unknown[id] {
				fmt.Fprintf(&b, "- `%s`: %s: %s\n", id, h.System, strings.TrimSpace(h.What+" "+code(h.Where)))
			}
		}
	}

	b.WriteString("\n## Per system\n\n| System | Ended | Upcoming end of life | Crypto findings needing action |\n| --- | --- | --- | --- |\n")
	for _, s := range r.Systems {
		fmt.Fprintf(&b, "| %s | %d | %d | %d |\n", cell.Replace(s.Name), s.Ended, s.Upcoming, s.Crypto)
	}
	_, err := io.WriteString(w, b.String())
	return err
}

func code(s string) string {
	if s == "" {
		return ""
	}
	return "`" + s + "`"
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// Verified returns ", verified on YYYY-MM-DD" for a date, or "" when there is none.
func Verified(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return ", verified on " + t.Format(time.DateOnly)
}
