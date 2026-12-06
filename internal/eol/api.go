package eol

import (
	"encoding/json"
	"fmt"
	"io"
)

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
