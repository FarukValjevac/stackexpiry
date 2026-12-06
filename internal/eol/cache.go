package eol

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

func (c *Client) cachePath(name string) string { return filepath.Join(c.CacheDir, name+".json") }

func (c *Client) readCache(name string) (*Product, time.Duration, error) {
	if c.CacheDir == "" {
		return nil, 0, errors.New("no cache")
	}
	f, err := os.Open(c.cachePath(name))
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = f.Close() }() // read only: a close error loses nothing
	info, err := f.Stat()
	if err != nil {
		return nil, 0, err
	}
	var p Product
	if err := json.NewDecoder(f).Decode(&p); err != nil {
		return nil, 0, err
	}
	return &p, time.Since(info.ModTime()), nil
}

// writeCache stores p under the name asked for, so aliases hit the cache too. Failures only cost a refetch.
func (c *Client) writeCache(name string, p *Product) {
	if c.CacheDir == "" || os.MkdirAll(c.CacheDir, 0o755) != nil {
		return
	}
	if b, err := json.Marshal(p); err == nil {
		_ = os.WriteFile(c.cachePath(name), b, 0o644)
	}
}
