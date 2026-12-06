// Command stackexpiry lists what in a project stops working, or stops being safe, within the next 12 months.
package main

import (
	"os"

	"github.com/FarukValjevac/stackexpiry/internal/cli"
)

// version is set at build time with -ldflags "-X main.version=v1.2.3".
var version = "dev"

func main() {
	cli.Version = version
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
