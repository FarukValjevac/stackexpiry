package cli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"text/tabwriter"
	"time"

	"github.com/FarukValjevac/stackexpiry/internal/eol"
)

// lookup prints the release cycles of a product, or one cycle, with their end-of-life dates and the source.
func lookup(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("lookup", flag.ContinueOnError)
	fs.SetOutput(stderr)
	offline := fs.Bool("offline", false, "use only the endoflife.date data built into stackexpiry")
	if err := fs.Parse(args); err != nil || fs.NArg() < 1 || fs.NArg() > 2 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	c := eol.New()
	c.Offline = *offline
	p, err := c.Product(context.Background(), fs.Arg(0))
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	releases := p.Releases
	if fs.NArg() == 2 {
		r, ok := p.Release(fs.Arg(1))
		if !ok {
			fmt.Fprintf(stderr, "%s has no release cycle %q; list them with: stackexpiry lookup %s\n", p.Label, fs.Arg(1), p.Name)
			return 1
		}
		releases = []eol.Release{r}
	}
	tw := tabwriter.NewWriter(stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintf(tw, "%s\tReleased\tEnd of life\n", p.Label)
	for _, r := range releases {
		row := r.Name + "\t" + r.ReleaseDate.String() + "\t" + r.EOL.String()
		if st := status(r.EOL); st != "" {
			row += "\t" + st
		}
		fmt.Fprintln(tw, row)
	}
	_ = tw.Flush()
	fmt.Fprintln(stdout, "Source:", p.Link)
	if *offline {
		if s, err := eol.LoadSnapshot(); err == nil {
			fmt.Fprintln(stdout, "Data: built into stackexpiry, from endoflife.date as of", s.GeneratedAt[:10])
		}
	}
	return 0
}

// status says whether an end-of-life date has passed, and if not, how far away it is.
func status(d eol.Date) string {
	if d.IsZero() {
		return ""
	}
	today := now().Truncate(24 * time.Hour)
	if !d.After(today) {
		return "ended"
	}
	return fmt.Sprintf("in %d days", int(d.Sub(today).Hours()/24))
}
