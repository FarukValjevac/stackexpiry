// Package eol reads end-of-life data from endoflife.date (https://endoflife.date), with a local file cache.
package eol

//go:generate go run ./gen

import (
	"encoding/json"
	"errors"
	"regexp"
	"time"
)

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
	Partial  bool      `json:"-"` // lists only cycles with an announced date: any other has no date yet (registry)
}

// Release is one release cycle of a product, such as Node.js 18. A zero Date means the source gives no date.
type Release struct {
	Name        string `json:"name"`
	Label       string `json:"label"`
	ReleaseDate Date   `json:"releaseDate"`
	EOAS        Date   `json:"eoasFrom"` // end of active support
	EOL         Date   `json:"eolFrom"`  // end of life: no more security fixes
	Latest      string `json:"latest,omitempty"`
	Source      string `json:"-"` // where this release's date comes from, when not the product's Link (registry)
	Fix         string `json:"-"` // what to do before the date (registry)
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

// UnmarshalJSON reads "2006-01-02" or null; null leaves the date zero.
func (d *Date) UnmarshalJSON(b []byte) error {
	var s *string
	if err := json.Unmarshal(b, &s); err != nil || s == nil {
		return err
	}
	t, err := time.Parse(time.DateOnly, *s)
	d.Time = t
	return err
}

// MarshalJSON writes "2006-01-02", or null for a zero date.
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
