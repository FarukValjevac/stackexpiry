package match

import (
	"context"

	"github.com/FarukValjevac/stackexpiry/internal/eol"
	"github.com/FarukValjevac/stackexpiry/internal/registry"
)

// registryProducts answers from stackexpiry's own deadline files first, then from next.
type registryProducts struct {
	own  map[string]*eol.Product
	next Products
}

// WithRegistry returns products that look up the products of the deadline files first, then next. A deadline file
// lists only versions with an announced date, each with its own source; any other version has no date yet.
func WithRegistry(files []registry.File, next Products) Products {
	own := map[string]*eol.Product{}
	for _, f := range files {
		p := &eol.Product{Name: f.Product, Label: f.Title, Partial: true}
		for _, e := range f.Entries {
			p.Releases = append(p.Releases, eol.Release{Name: e.Version, Label: e.Version, EOL: eol.Date{Time: e.Date.Time}, Source: e.Source, Fix: e.Fix})
		}
		own[f.Product] = p
	}
	return registryProducts{own, next}
}

// Product returns the deadline file's product, or asks next.
func (r registryProducts) Product(ctx context.Context, name string) (*eol.Product, error) {
	if p, ok := r.own[name]; ok {
		return p, nil
	}
	return r.next.Product(ctx, name)
}
