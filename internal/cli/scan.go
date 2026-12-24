package cli

import (
	"cmp"
	"context"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/FarukValjevac/stackexpiry/internal/detect"
	"github.com/FarukValjevac/stackexpiry/internal/eol"
	"github.com/FarukValjevac/stackexpiry/internal/match"
	"github.com/FarukValjevac/stackexpiry/internal/registry"
	"github.com/FarukValjevac/stackexpiry/internal/report"
	"github.com/FarukValjevac/stackexpiry/internal/scan"
	"github.com/FarukValjevac/stackexpiry/internal/sources"
	deadlinefiles "github.com/FarukValjevac/stackexpiry/registry"
)

// scanCmd scans one or more systems and prints what they use with the end-of-life dates, soonest first.
func scanCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("scan", flag.ContinueOnError)
	fs.SetOutput(stderr)
	offline := fs.Bool("offline", false, "use only the endoflife.date data built into stackexpiry")
	lookahead := fs.String("lookahead", "1y", "list what ends within this window: 30d, 8w, 6m, 1y or all")
	fail := fs.Bool("fail", false, "exit with code 1 when something has ended or ends within the window")
	format := fs.String("format", "text", "output format: text, json, sarif or markdown")
	repos := fs.String("repos", "", "file with one folder or Git URL per line to scan as well")
	org := fs.String("org", "", "GitHub organisation or user whose repositories to scan as well")
	noColor := fs.Bool("no-color", false, "plain text even in a terminal; NO_COLOR does the same")
	var patterns patternList
	fs.Var(&patterns, "exclude", "leave out paths that match this pattern, such as tests/fixtures; repeatable")
	if err := fs.Parse(args); err != nil {
		fmt.Fprint(stderr, usage)
		return 2
	}
	exclude, err := detect.NewExclude(patterns)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	until, err := windowEnd(*lookahead, now())
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	if !slices.Contains([]string{"text", "json", "sarif", "markdown"}, *format) {
		fmt.Fprintf(stderr, "--format must be text, json, sarif or markdown, not %q\n", *format)
		return 2
	}
	entries := fs.Args()
	if *repos != "" {
		listed, err := readList(*repos)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		entries = append(entries, listed...)
	}
	ctx := context.Background()
	if *org != "" {
		token := cmp.Or(os.Getenv("GITHUB_TOKEN"), os.Getenv("GH_TOKEN"))
		listed, err := sources.OrgRepos(ctx, &http.Client{Timeout: time.Minute}, *org, token)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		if len(listed) == 0 {
			fmt.Fprintf(stderr, "%s has no repositories to scan (archived repositories and forks are skipped)\n", *org)
			return 1
		}
		entries = append(entries, listed...)
	}
	if len(entries) == 0 {
		entries = []string{"."}
	}

	tmp, err := os.MkdirTemp("", "stackexpiry-")
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	status := newProgress(stderr)
	stderr = status
	srcs, errs := sources.Fetch(ctx, entries, tmp, func(n, total int) {
		status.show(fmt.Sprintf("fetching %d/%d repositories", n, total))
	})
	for _, e := range errs {
		fmt.Fprintln(stderr, "warning:", e)
	}
	if len(srcs) == 0 {
		return 1
	}

	c := eol.New()
	c.Offline = *offline
	files, problems := registry.Load(deadlinefiles.Files)
	for _, p := range problems { // the files are checked in CI; a problem here is a build mistake
		fmt.Fprintln(stderr, "warning: registry:", p)
	}
	products := match.WithRegistry(files, c)
	var systems []report.System
	var all []match.Result
	for _, src := range srcs {
		if !*offline {
			status.show("reading endoflife.date")
		}
		results, problems := scan.Scan(ctx, os.DirFS(src.Dir), products, now(), exclude)
		for _, p := range problems {
			fmt.Fprintln(stderr, "warning:", src.Name+":", p)
		}
		systems = append(systems, report.System{Name: src.Name, Repository: cmp.Or(src.Repository, repository(src.Dir)), Results: results})
		for _, r := range results {
			if len(srcs) > 1 {
				r.File = report.Where(src.Name, r.File)
			}
			all = append(all, r)
		}
	}
	status.clear()
	scan.Sort(all)
	shown, later := all, []match.Result(nil)
	if !until.IsZero() {
		shown, later = report.Window(all, until)
	}
	switch *format {
	case "json":
		err = report.JSON(stdout, systems, until, now(), currentVersion())
	case "sarif":
		err = report.SARIF(stdout, systems, until, now(), currentVersion())
	case "markdown":
		err = write(stdout, shown, later, until, report.Style{}, report.Markdown)
	default:
		style := report.Style{On: colorOn(*noColor, stdout)}
		err = write(stdout, shown, later, until, style, func(w io.Writer, results []match.Result, now time.Time) error {
			return style.Text(w, results, until, now)
		})
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if len(errs) > 0 || *fail && report.Due(shown) {
		return 1
	}
	return 0
}

// readList reads the --repos file.
func readList(name string) ([]string, error) {
	f, err := os.Open(name) //nolint:gosec // the user names the file to read
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }() // read only
	return sources.ReadList(f)
}

// write prints the rows in the window, the summary when style is on, then one line for the rest.
func write(w io.Writer, shown, later []match.Result, until time.Time, style report.Style,
	table func(io.Writer, []match.Result, time.Time) error,
) error {
	if len(shown) == 0 && len(later) > 0 {
		if _, err := fmt.Fprintf(w, "Nothing ends by %s.\n", until.Format(time.DateOnly)); err != nil {
			return err
		}
	} else if err := table(w, shown, now()); err != nil {
		return err
	}
	style.Summary(w, slices.Concat(shown, later), until, now())
	return report.Later(w, len(later), until)
}

// patternList collects a flag that can be given several times.
type patternList []string

func (p *patternList) String() string { return strings.Join(*p, ",") }

// Set adds one pattern.
func (p *patternList) Set(v string) error {
	*p = append(*p, v)
	return nil
}
