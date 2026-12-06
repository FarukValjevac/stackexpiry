package eol

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Client looks up products. The zero value is not usable: start from New.
type Client struct {
	HTTP     *http.Client
	BaseURL  string        // API root, without a trailing slash
	CacheDir string        // one JSON file per product; empty disables the cache
	TTL      time.Duration // how long a cached product counts as fresh
	Offline  bool          // use only the snapshot built into the binary
}

// New returns a client for the public API, caching in the user cache folder for 24 hours.
func New() *Client {
	c := &Client{HTTP: http.DefaultClient, BaseURL: "https://endoflife.date/api/v1", TTL: 24 * time.Hour}
	if dir, err := os.UserCacheDir(); err == nil {
		c.CacheDir = filepath.Join(dir, "stackexpiry", "eol")
	}
	return c
}

// Product returns a product by name or alias: from a fresh cache entry, else the API, else a stale cache entry,
// else the snapshot built into the binary. With Offline set, only the snapshot is used.
func (c *Client) Product(ctx context.Context, name string) (*Product, error) {
	name = strings.ToLower(strings.TrimSpace(name))
	if !validName.MatchString(name) {
		return nil, fmt.Errorf("%w %q: not a valid product name", ErrUnknownProduct, name)
	}
	if c.Offline {
		return fromSnapshot(name)
	}
	cached, age, cacheErr := c.readCache(name)
	if cacheErr == nil && age < c.TTL {
		return cached, nil
	}
	p, err := c.fetch(ctx, name)
	if err == nil {
		c.writeCache(name, p)
		return p, nil
	}
	if errors.Is(err, ErrUnknownProduct) {
		return nil, err
	}
	if cacheErr == nil {
		return cached, nil // offline or API down: stale data beats none
	}
	if p, snapErr := fromSnapshot(name); snapErr == nil {
		return p, nil
	}
	return nil, err
}

func (c *Client) fetch(ctx context.Context, name string) (*Product, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+"/products/"+name+"/", nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("endoflife.date: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	switch {
	case resp.StatusCode == http.StatusNotFound:
		return nil, fmt.Errorf("%w %q on endoflife.date", ErrUnknownProduct, name)
	case resp.StatusCode != http.StatusOK:
		return nil, fmt.Errorf("endoflife.date: %s", resp.Status)
	}
	return Decode(resp.Body)
}
