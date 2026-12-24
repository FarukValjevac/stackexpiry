// Package match connects findings to deadlines: it maps a found version to a release cycle of its product and
// attaches that cycle's end-of-life date and source.
package match

import (
	"cmp"
	"context"
	"strings"
	"time"

	"github.com/FarukValjevac/stackexpiry/internal/detect"
	"github.com/FarukValjevac/stackexpiry/internal/eol"
)

// Result is a finding with its deadline. When no cycle matched, Cycle is empty and Note says why.
type Result struct {
	detect.Finding
	Label  string   // product name for people, such as Node.js
	Cycle  string   // the matched release cycle, such as 20
	EOL    eol.Date // zero when the source gives no date yet
	Source string   // where the date comes from
	Fix    string   // what to do before the date; empty when the source gives none
	Note   string   // why nothing matched; empty when a cycle matched
}

// Products looks up end-of-life data by product name. *eol.Client implements it.
type Products interface {
	Product(ctx context.Context, name string) (*eol.Product, error)
}

// Match returns one result per finding, in the same order. Findings that match nothing stay in the result. now is
// the day of the scan: a cycle that ends within a year of it gets the next supported cycle as its fix.
func Match(ctx context.Context, products Products, findings []detect.Finding, now time.Time) []Result {
	cache := map[string]*eol.Product{}
	errs := map[string]error{}
	results := make([]Result, 0, len(findings))
	for _, f := range findings {
		r := Result{Finding: f, Label: f.Product}
		p, ok := cache[f.Product]
		if !ok && errs[f.Product] == nil {
			var err error
			if p, err = products.Product(ctx, f.Product); err != nil {
				errs[f.Product] = err
			} else {
				cache[f.Product] = p
			}
		}
		switch {
		case errs[f.Product] != nil:
			r.Note = errs[f.Product].Error()
		case f.Version == "":
			r.Label, r.Source = p.Label, p.Link
			r.Note = "names no version"
		default:
			r.Label, r.Source = p.Label, p.Link
			rel, ok := Cycle(p, f.Version)
			switch {
			case ok:
				r.Cycle, r.EOL, r.Fix = rel.Name, rel.EOL, rel.Fix
				r.Source = cmp.Or(rel.Source, r.Source)
				if r.Fix == "" && !p.Partial {
					r.Fix = nextFix(p, rel, now)
				}
			case p.Partial:
				r.Cycle = f.Version // no end announced for it
			default:
				r.Note = "no " + p.Label + " release cycle matches " + f.Version
			}
		}
		results = append(results, r)
	}
	return results
}

// Cycle returns the release cycle a version belongs to: the cycle whose name is the longest leading part of the
// version. 3.10.4 belongs to Python 3.10, 20.11.0 to Node.js 20, 1.24.0 to Go 1.24. A Partial product, one from a
// deadline file, matches only the exact name: gpt-5.2 is another model than gpt-5, not a version of it.
func Cycle(p *eol.Product, version string) (eol.Release, bool) {
	if p.Partial {
		return p.Release(version)
	}
	parts := strings.Split(strings.TrimPrefix(version, "v"), ".")
	for n := len(parts); n > 0; n-- {
		if r, ok := p.Release(strings.Join(parts[:n], ".")); ok {
			return r, true
		}
	}
	return eol.Release{}, false
}

// nextFix names the oldest release cycle, not older than rel, that is still supported a year after now, when rel
// itself ends before that. It is empty when rel lasts long enough or no cycle qualifies.
func nextFix(p *eol.Product, rel eol.Release, now time.Time) string {
	year := now.AddDate(1, 0, 0)
	if rel.EOL.IsZero() || rel.EOL.After(year) {
		return ""
	}
	var best eol.Release
	for _, c := range p.Releases {
		if c.Name == rel.Name || c.ReleaseDate.Before(rel.ReleaseDate.Time) || (!c.EOL.IsZero() && !c.EOL.After(year)) {
			continue
		}
		if best.Name == "" || c.ReleaseDate.Before(best.ReleaseDate.Time) {
			best = c
		}
	}
	switch {
	case best.Name == "":
		return ""
	case best.EOL.IsZero():
		return "Move to " + p.Label + " " + best.Name + " or newer."
	}
	return "Move to " + p.Label + " " + best.Name + " or newer, supported until " + best.EOL.String() + "."
}
