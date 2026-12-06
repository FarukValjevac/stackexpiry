package cli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/FarukValjevac/stackexpiry/internal/eol"
	"github.com/FarukValjevac/stackexpiry/internal/report"
	"github.com/FarukValjevac/stackexpiry/internal/scan"
)

// scanCmd scans a project folder and prints what it uses with the end-of-life dates, soonest first.
func scanCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("scan", flag.ContinueOnError)
	fs.SetOutput(stderr)
	offline := fs.Bool("offline", false, "use only the endoflife.date data built into stackexpiry")
	if err := fs.Parse(args); err != nil || fs.NArg() > 1 {
		fmt.Fprint(stderr, usage)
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
	if err := report.Text(stdout, results, now()); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}
