package cli

import (
	"flag"
	"fmt"
	"io"
	"time"

	"github.com/FarukValjevac/stackexpiry/internal/deadlines"
	"github.com/FarukValjevac/stackexpiry/internal/eol"
	"github.com/FarukValjevac/stackexpiry/internal/joint"
	"github.com/FarukValjevac/stackexpiry/internal/report"
)

// cryptoDeadlines returns the crypto deadlines and where they come from; tests replace it.
var cryptoDeadlines = func() ([]deadlines.Deadline, string, error) {
	ds, err := deadlines.Builtin()
	return ds, deadlines.Imported(), err
}

// deadlinesCmd lists published deadlines of one area. The only area so far is crypto.
func deadlinesCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("deadlines", flag.ContinueOnError)
	fs.SetOutput(stderr)
	lookahead := fs.String("lookahead", "all", "list what is due within this window: 30d, 8w, 6m, 1y or all")
	if err := fs.Parse(args); err != nil || fs.NArg() != 1 || fs.Arg(0) != "crypto" {
		fmt.Fprint(stderr, usage)
		return 2
	}
	until, err := windowEnd(*lookahead, now())
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	ds, from, err := cryptoDeadlines()
	if err != nil {
		fmt.Fprintln(stderr, "built-in crypto deadlines:", err)
		return 1
	}
	if len(ds) == 0 {
		fmt.Fprintln(stdout, "No crypto deadlines imported yet. They come from pq-readiness: https://github.com/FarukValjevac/pq-readiness")
		return 0
	}
	fmt.Fprintf(stdout, "Crypto deadlines, maintained by pq-readiness (%s):\n", from)
	later := 0
	for _, d := range ds {
		if !until.IsZero() && d.Date.After(until) {
			later++
			continue
		}
		date := eol.Date{Time: d.Date}
		fmt.Fprintf(stdout, "\n%s  %s  %s (%s)\n  %s\n", date, report.Status(date, now()), d.Kind, d.Status, d.Title)
		if a := d.Affects(); a != "" {
			fmt.Fprintln(stdout, "  affects:", a)
		}
		fmt.Fprintln(stdout, "  fix:    ", d.Fix)
		fmt.Fprintln(stdout, "  source: ", d.Source+joint.Verified(d.LastVerified))
	}
	if later > 0 {
		fmt.Fprintf(stdout, "\n%d more after %s; --lookahead all lists them.\n", later, until.Format(time.DateOnly))
	}
	fmt.Fprintln(stdout, "\nWhich of your systems are affected: https://github.com/FarukValjevac/pq-readiness")
	return 0
}
