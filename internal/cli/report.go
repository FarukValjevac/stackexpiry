package cli

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/FarukValjevac/stackexpiry/internal/joint"
)

// reportCmd joins JSON results of stackexpiry and pq-readiness into one Markdown report.
func reportCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("report", flag.ContinueOnError)
	fs.SetOutput(stderr)
	lookahead := fs.String("lookahead", "all", "list deadlines within this window: 30d, 8w, 6m, 1y or all")
	if err := fs.Parse(args); err != nil || fs.NArg() == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	until, err := windowEnd(*lookahead, now())
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	var inputs []joint.Input
	for _, name := range fs.Args() {
		data, err := os.ReadFile(name) //nolint:gosec // the user names the files to read
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		in, err := joint.Parse(name, data)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		inputs = append(inputs, in)
	}
	crypto, _, err := cryptoDeadlines()
	if err != nil {
		fmt.Fprintln(stderr, "built-in crypto deadlines:", err)
		return 1
	}
	if err := joint.Build(inputs, crypto, now()).Markdown(stdout, until); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}
