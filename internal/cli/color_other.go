//go:build !windows

package cli

import "os"

// enableColor reports whether the terminal shows ANSI colours; terminals outside Windows do.
func enableColor(*os.File) bool { return true }
