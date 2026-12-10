package cli

import (
	"io"
	"os"
)

// colorOn reports whether the text report may use colours: stdout is a terminal, --no-color is not set and NO_COLOR
// (https://no-color.org) is unset or empty. Pipes, files and CI logs get plain text.
func colorOn(noColor bool, stdout io.Writer) bool {
	if noColor || os.Getenv("NO_COLOR") != "" {
		return false
	}
	f, ok := stdout.(*os.File)
	if !ok {
		return false
	}
	info, err := f.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice == 0 {
		return false
	}
	return enableColor(f)
}
