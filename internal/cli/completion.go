package cli

import (
	"embed"
	"fmt"
	"io"
)

//go:embed completion
var completionScripts embed.FS

// completion prints the completion script of one shell.
func completion(args []string, stdout, stderr io.Writer) int {
	if len(args) == 1 {
		if script, err := completionScripts.ReadFile("completion/stackexpiry." + args[0]); err == nil {
			fmt.Fprintf(stdout, "%s", script)
			return 0
		}
	}
	fmt.Fprint(stderr, usage)
	return 2
}
