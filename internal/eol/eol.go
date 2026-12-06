// Package eol reads end-of-life data from endoflife.date (https://endoflife.date), with a local file cache.
package eol

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

//go:generate go run ./gen

// ErrUnknownProduct means endoflife.date has no product with that name.
var ErrUnknownProduct = errors.New("unknown product")

// validName matches endoflife.date product names; it also keeps names safe as URL paths and file names.
var validName = regexp.MustCompile(`^[a-z0-9][a-z0-9._+-]*$`)

// Product is one product on endoflife.date, trimmed to what stackexpiry uses.
type Product struct {
	Name     string    `json:"name"`
	Label    string    `json:"label"`
	Aliases  []string  `json:"aliases,omitempty"`
	Link     string    `json:"link"` // the endoflife.date page: the source of every date below
	Releases []Release `json:"releases"`
}

// Release is one release cycle of a product, such as Node.js 18. A zero Date means the source gives no date.
type Release struct {
	Name        string `json:"name"`
	Label       string `json:"label"`
	ReleaseDate Date   `json:"releaseDate"`
	EOAS        Date   `json:"eoasFrom"` // end of active support
	EOL         Date   `json:"eolFrom"`  // end of life: no more security fixes
	Latest      string `json:"latest,omitempty"`
}

// Release returns the release cycle with the given name.
func (p *Product) Release(name string) (Release, bool) {
	for _, r := range p.Releases {
		if r.Name == name {
			return r, true
		}
	}
	return Release{}, false
}

// Date is a calendar date that decodes from "2006-01-02" or null.
type Date struct{ time.Time }

func (d *Date) UnmarshalJSON(b []byte) error {
	var s *string
	if err := json.Unmarshal(b, &s); err != nil || s == nil {
		return err
	}
	t, err := time.Parse(time.DateOnly, *s)
	d.Time = t
	return err
}

func (d Date) MarshalJSON() ([]byte, error) {
	if d.IsZero() {
		return []byte("null"), nil
	}
	return json.Marshal(d.Format(time.DateOnly))
}

func (d Date) String() string {
	if d.IsZero() {
		return "unknown"
	}
	return d.Format(time.DateOnly)
}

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

// APIProduct is one product as the v1 API returns it, in /products/<name>/ and /products/full/.
type APIProduct struct {
	Name     string                `json:"name"`
	Label    string                `json:"label"`
	Aliases  []string              `json:"aliases"`
	Links    struct{ HTML string } `json:"links"`
	Releases []struct {
		Release
		Latest *struct{ Name string } `json:"latest"`
	} `json:"releases"`
}

// Product trims an API product to what stackexpiry uses.
func (a APIProduct) Product() *Product {
	p := &Product{Name: a.Name, Label: a.Label, Aliases: a.Aliases, Link: a.Links.HTML}
	for _, r := range a.Releases {
		if r.Latest != nil {
			r.Release.Latest = r.Latest.Name
		}
		p.Releases = append(p.Releases, r.Release)
	}
	return p
}

// Decode reads a v1 API product response.
func Decode(r io.Reader) (*Product, error) {
	var a struct{ Result APIProduct }
	if err := json.NewDecoder(r).Decode(&a); err != nil {
		return nil, fmt.Errorf("decode endoflife.date response: %w", err)
	}
	return a.Result.Product(), nil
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
