// Command stackexpiry lists what in a project stops working, or stops being safe, within the next 12 months.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"text/tabwriter"
	"time"

	"github.com/FarukValjevac/stackexpiry/internal/eol"
	"github.com/FarukValjevac/stackexpiry/internal/registry"
)

// now is the current time; tests replace it.
var now = time.Now

// version is set at build time with -ldflags "-X main.version=v1.2.3".
var version = "dev"

const usage = `Usage:
  stackexpiry scan [path]                         list what expires in the project at path (default: .)
  stackexpiry lookup [--offline] <product> [cycle]  show end-of-life dates from endoflife.date
  stackexpiry registry check [dir]                validate the deadline files (default: registry)
  stackexpiry --version                           print the version
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run executes the command line and returns the exit code: 0 success, 2 usage error.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	switch args[0] {
	case "--version", "-version", "version":
		fmt.Fprintln(stdout, "stackexpiry", currentVersion())
		return 0
	case "-h", "--help", "help":
		fmt.Fprint(stdout, usage)
		return 0
	case "registry":
		if len(args) < 2 || args[1] != "check" || len(args) > 3 {
			fmt.Fprint(stderr, usage)
			return 2
		}
		dir := "registry"
		if len(args) == 3 {
			dir = args[2]
		}
		return registryCheck(dir, stdout, stderr)
	case "lookup":
		return lookup(args[1:], stdout, stderr)
	case "scan":
		if len(args) > 2 {
			fmt.Fprint(stderr, usage)
			return 2
		}
		fmt.Fprintln(stdout, "scan is not implemented yet")
		return 0
	}
	fmt.Fprintf(stderr, "unknown command %q\n\n%s", args[0], usage)
	return 2
}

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

// registryCheck validates every deadline file in dir and prints one line per problem.
func registryCheck(dir string, stdout, stderr io.Writer) int {
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		fmt.Fprintf(stderr, "no registry folder at %s\n", dir)
		return 1
	}
	files, problems := registry.Load(os.DirFS(dir))
	for _, p := range problems {
		fmt.Fprintln(stdout, filepath.Join(dir, p.String()))
	}
	if len(problems) > 0 {
		fmt.Fprintf(stdout, "%d problems; see CONTRIBUTING.md, section Deadlines\n", len(problems))
		return 1
	}
	fmt.Fprintf(stdout, "%d deadline files OK\n", len(files))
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

// currentVersion prefers the build-time version, then the module version from "go install ...@vX".
func currentVersion() string {
	if version != "dev" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return version
}
