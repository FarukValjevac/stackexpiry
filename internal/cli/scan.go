package cli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/FarukValjevac/stackexpiry/internal/eol"
	"github.com/FarukValjevac/stackexpiry/internal/match"
	"github.com/FarukValjevac/stackexpiry/internal/report"
	"github.com/FarukValjevac/stackexpiry/internal/scan"
)

// scanCmd scans a project folder and prints what it uses with the end-of-life dates, soonest first.
func scanCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("scan", flag.ContinueOnError)
	fs.SetOutput(stderr)
	offline := fs.Bool("offline", false, "use only the endoflife.date data built into stackexpiry")
	lookahead := fs.String("lookahead", "1y", "list what ends within this window: 30d, 8w, 6m, 1y or all")
	fail := fs.Bool("fail", false, "exit with code 1 when something has ended or ends within the window")
	format := fs.String("format", "text", "output format: text or json")
	if err := fs.Parse(args); err != nil || fs.NArg() > 1 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	until, err := windowEnd(*lookahead, now())
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	if *format != "text" && *format != "json" {
		fmt.Fprintf(stderr, "--format must be text or json, not %q\n", *format)
		return 2
	}
	dir := "."
	if fs.NArg() == 1 {
		dir = fs.Arg(0)
	}
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		fmt.Fprintf(stderr, "no folder at %s\n", dir)
		return 1
	}
	c := eol.New()
	c.Offline = *offline
	results, problems := scan.Scan(context.Background(), os.DirFS(dir), c)
	for _, p := range problems {
		fmt.Fprintln(stderr, "warning:", p)
	}
	shown, later := results, []match.Result(nil)
	if !until.IsZero() {
		shown, later = report.Window(results, until)
	}
	if *format == "json" {
		err = report.JSON(stdout, []report.System{{Name: dir, Results: results}}, until, now(), currentVersion())
	} else {
		err = write(stdout, shown, later, until)
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if *fail && report.Due(shown) {
		return 1
	}
	return 0
}

// write prints the rows in the window, then one line for the rest.
func write(w io.Writer, shown, later []match.Result, until time.Time) error {
	if len(shown) == 0 && len(later) > 0 {
		if _, err := fmt.Fprintf(w, "Nothing ends by %s.\n", until.Format(time.DateOnly)); err != nil {
			return err
		}
	} else if err := report.Text(w, shown, now()); err != nil {
		return err
	}
	return report.Later(w, len(later), until)
}
