// Package cli is the stackexpiry command line: it parses arguments, calls the internal packages and prints results.
package cli

import (
	"fmt"
	"io"
	"runtime/debug"
	"time"

	"github.com/FarukValjevac/stackexpiry/internal/sources"
)

// Version is the build version; cmd/stackexpiry sets it from -ldflags.
var Version = "dev"

// now is the current time; tests replace it.
var now = time.Now

// repository names the git repository that holds a folder (INTERFACES.md C4); tests replace it, since the answer
// depends on the clone the tests run in.
var repository = sources.Repository

const usage = `Usage:
  stackexpiry scan [--offline] [--lookahead 1y] [--fail] [--format text] [--repos FILE] [--org NAME]
                   [--exclude GLOB] [--no-color] [path...]
      List what the projects at the paths (default: .) use that ends within the window, in one timeline.
      --repos      file with one folder or Git URL per line; URLs are cloned shallow and removed afterwards
      --org        every repository of a GitHub organisation or user (not archived, no forks);
                   set GITHUB_TOKEN for private repositories and a higher rate limit
      --exclude    leave out paths that match, such as tests/fixtures or "**/vendor"; repeatable
      --lookahead  30d, 8w, 6m, 1y (default) or all
      --fail       exit with code 1 if something has ended or ends within the window
      --format     text (default), markdown, json (every result with its state, for other tools)
                   or sarif (alerts for GitHub code scanning)
      --offline    use only the endoflife.date data built into stackexpiry
      --no-color   plain text even in a terminal; so does the NO_COLOR environment variable

  stackexpiry lookup [--offline] <product> [cycle]
      Show end-of-life dates from endoflife.date.

  stackexpiry deadlines [--lookahead all] crypto
      Crypto deadlines (Chrome's P-256 distrust, NIST IR 8547) with what they affect and the fix,
      maintained by pq-readiness, which checks which of your systems are affected.

  stackexpiry report [--lookahead all] FILE...
      One Markdown report from JSON results of stackexpiry (scan --format json) and pq-readiness:
      what needs action now, every deadline by date with the affected systems, the fix and the source.

  stackexpiry registry check [dir]
      Validate the deadline files (default: registry).

  stackexpiry completion bash|zsh|fish
      Print a script that completes commands, flags and their values with the Tab key.

  stackexpiry --version
      Print the version.
`

// Run executes the command line and returns the exit code: 0 success, 1 failure, 2 usage error.
func Run(args []string, stdout, stderr io.Writer) int {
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
	case "deadlines":
		return deadlinesCmd(args[1:], stdout, stderr)
	case "report":
		return reportCmd(args[1:], stdout, stderr)
	case "completion":
		return completion(args[1:], stdout, stderr)
	case "scan":
		return scanCmd(args[1:], stdout, stderr)
	}
	fmt.Fprintf(stderr, "unknown command %q\n\n%s", args[0], usage)
	return 2
}

// currentVersion prefers the build-time version, then the module version from "go install ...@vX".
func currentVersion() string {
	if Version != "dev" {
		return Version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return Version
}
