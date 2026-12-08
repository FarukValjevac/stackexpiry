package match

import (
	"context"
	"testing"
	"time"

	"github.com/FarukValjevac/stackexpiry/internal/detect"
	"github.com/FarukValjevac/stackexpiry/internal/eol"
	_ "github.com/FarukValjevac/stackexpiry/internal/testkit" // blocks the network
)

func date(s string) eol.Date {
	t, _ := time.Parse(time.DateOnly, s)
	return eol.Date{Time: t}
}

var python = &eol.Product{Name: "python", Label: "Python", Link: "https://endoflife.date/python", Releases: []eol.Release{
	{Name: "3.10", EOL: date("2026-10-31")}, {Name: "3.1", EOL: date("2012-04-09")}, {Name: "3.13", EOL: date("2029-10-31")},
}}

// products serves python and counts lookups; any other product is unknown.
type products struct{ calls int }

func (p *products) Product(_ context.Context, name string) (*eol.Product, error) {
	p.calls++
	if name == "python" {
		return python, nil
	}
	return nil, eol.ErrUnknownProduct
}

func TestCycle(t *testing.T) {
	for version, want := range map[string]string{"3.10.4": "3.10", "3.10": "3.10", "3.1.2": "3.1", "v3.13.0": "3.13", "3": "", "4.0": ""} {
		r, ok := Cycle(python, version)
		if r.Name != want || ok != (want != "") {
			t.Errorf("Cycle(%q) = %q, %v; want %q", version, r.Name, ok, want)
		}
	}
}

func TestMatch(t *testing.T) {
	p := &products{}
	results := Match(context.Background(), p, []detect.Finding{
		{Product: "python", Value: ">=3.10", Version: "3.10", Confidence: detect.Range},
		{Product: "python", Value: "3.13.1", Version: "3.13.1", Confidence: detect.Exact},
		{Product: "python", Value: "pypy", Version: ""},
		{Product: "python", Value: "2.7", Version: "2.7"},
		{Product: "cobol", Value: "85", Version: "85"},
	}, time.Now())
	want := []struct{ cycle, eol, note string }{
		{"3.10", "2026-10-31", ""},
		{"3.13", "2029-10-31", ""},
		{"", "unknown", "names no version"},
		{"", "unknown", "no Python release cycle matches 2.7"},
		{"", "unknown", "unknown product"},
	}
	for i, w := range want {
		r := results[i]
		if r.Cycle != w.cycle || r.EOL.String() != w.eol || r.Note != w.note {
			t.Errorf("result %d = cycle %q, EOL %s, note %q; want %+v", i, r.Cycle, r.EOL, r.Note, w)
		}
	}
	if results[0].Source != "https://endoflife.date/python" || results[0].Label != "Python" {
		t.Errorf("source, label = %q, %q", results[0].Source, results[0].Label)
	}
	if p.calls != 2 {
		t.Errorf("lookups = %d, want 2 (one per product)", p.calls)
	}
}

func TestNextFix(t *testing.T) {
	node := &eol.Product{Name: "nodejs", Label: "Node.js", Releases: []eol.Release{
		{Name: "24", ReleaseDate: date("2025-05-06"), EOL: date("2028-04-30")},
		{Name: "23", ReleaseDate: date("2024-10-16"), EOL: date("2025-06-01")},
		{Name: "22", ReleaseDate: date("2024-04-24"), EOL: date("2027-04-30")},
		{Name: "20", ReleaseDate: date("2023-04-18"), EOL: date("2026-04-30")},
		{Name: "18", ReleaseDate: date("2022-04-19"), EOL: date("2025-04-30")},
		{Name: "16", ReleaseDate: date("2021-04-20"), EOL: date("2029-01-01")}, // older: never suggested
	}}
	now := date("2026-03-01").Time
	for cycle, want := range map[string]string{
		"18": "Move to Node.js 22 or newer, supported until 2027-04-30.",
		"20": "Move to Node.js 22 or newer, supported until 2027-04-30.",
		"22": "", // supported for more than a year
		"24": "",
	} {
		rel, _ := node.Release(cycle)
		if got := nextFix(node, rel, now); got != want {
			t.Errorf("nextFix(%s) = %q, want %q", cycle, got, want)
		}
	}
	if got := nextFix(node, eol.Release{Name: "25", ReleaseDate: date("2025-10-01"), EOL: date("2026-04-01")}, now); got != "" {
		t.Errorf("no newer cycle qualifies: got %q, want empty", got)
	}
}
