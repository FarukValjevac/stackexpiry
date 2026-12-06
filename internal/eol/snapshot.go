package eol

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"
	"sync"
)

// Snapshot is every endoflife.date product at one point in time. snapshot.json.gz holds one, built into the binary;
// `go generate ./internal/eol` refreshes it.
type Snapshot struct {
	GeneratedAt string     `json:"generatedAt"` // when endoflife.date generated the data
	Products    []*Product `json:"products"`
}

//go:embed snapshot.json.gz
var snapshotGz []byte

// LoadSnapshot returns the snapshot built into the binary.
var LoadSnapshot = sync.OnceValues(func() (*Snapshot, error) {
	zr, err := gzip.NewReader(bytes.NewReader(snapshotGz))
	if err != nil {
		return nil, fmt.Errorf("read built-in snapshot: %w", err)
	}
	var s Snapshot
	if err := json.NewDecoder(zr).Decode(&s); err != nil {
		return nil, fmt.Errorf("read built-in snapshot: %w", err)
	}
	return &s, nil
})

func fromSnapshot(name string) (*Product, error) {
	s, err := LoadSnapshot()
	if err != nil {
		return nil, err
	}
	for _, p := range s.Products {
		if p.Name == name || slices.Contains(p.Aliases, name) {
			return p, nil
		}
	}
	return nil, fmt.Errorf("%w %q in the built-in endoflife.date data from %s", ErrUnknownProduct, name, s.GeneratedAt)
}
