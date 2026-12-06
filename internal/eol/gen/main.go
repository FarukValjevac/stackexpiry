// Command gen refreshes snapshot.json.gz from endoflife.date. Run it with: go generate ./internal/eol
package main

import (
	"compress/gzip"
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/FarukValjevac/stackexpiry/internal/eol"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "gen:", err)
		os.Exit(1)
	}
}

func run() error {
	resp, err := http.Get("https://endoflife.date/api/v1/products/full/")
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("endoflife.date: %s", resp.Status)
	}
	var full struct {
		GeneratedAt string           `json:"generated_at"`
		Result      []eol.APIProduct `json:"result"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&full); err != nil {
		return err
	}
	snap := eol.Snapshot{GeneratedAt: full.GeneratedAt}
	for _, a := range full.Result {
		snap.Products = append(snap.Products, a.Product())
	}

	f, err := os.Create("snapshot.json.gz")
	if err != nil {
		return err
	}
	zw, _ := gzip.NewWriterLevel(f, gzip.BestCompression)
	if err := json.NewEncoder(zw).Encode(snap); err != nil {
		return err
	}
	if err := zw.Close(); err != nil {
		return err
	}
	fmt.Printf("snapshot.json.gz: %d products, generated at %s\n", len(snap.Products), snap.GeneratedAt)
	return f.Close()
}
