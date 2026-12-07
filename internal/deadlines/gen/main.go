// Command gen imports crypto.yaml from the latest pq-readiness release. Run it with: go generate ./internal/deadlines
//
// When no release has a file stackexpiry can read, it keeps the current copy and only warns, so the monthly data
// refresh still refreshes everything else.
package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/FarukValjevac/stackexpiry/internal/deadlines"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "gen:", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	data, tag, err := deadlines.Import(ctx, http.DefaultClient)
	if err != nil {
		fmt.Fprintln(os.Stderr, "gen: keeping the current crypto.yaml:", err)
		return nil
	}
	if err := os.WriteFile("crypto.yaml", deadlines.File(data, tag), 0o600); err != nil {
		return err
	}
	fmt.Println("crypto.yaml: imported from pq-readiness", tag)
	return nil
}
