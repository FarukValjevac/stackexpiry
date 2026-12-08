package scan

import (
	"context"
	"testing"
	"testing/fstest"
	"time"

	"github.com/FarukValjevac/stackexpiry/internal/eol"
	_ "github.com/FarukValjevac/stackexpiry/internal/testkit" // blocks the network
)

type goOnly struct{}

func (goOnly) Product(_ context.Context, _ string) (*eol.Product, error) {
	d := func(s string) eol.Date { t, _ := time.Parse(time.DateOnly, s); return eol.Date{Time: t} }
	return &eol.Product{Name: "go", Label: "Go", Releases: []eol.Release{
		{Name: "1.27"}, {Name: "1.25", EOL: d("2026-08-19")}, {Name: "1.24", EOL: d("2026-02-10")},
	}}, nil
}

func TestScanSortsSoonestFirst(t *testing.T) {
	fsys := fstest.MapFS{
		"go.mod":        {Data: []byte("module a\n\ngo 1.27\n")},
		"b/go.mod":      {Data: []byte("module b\n\ngo 1.25.1\n")},
		"c/go.mod":      {Data: []byte("module c\n\ngo 1.24\n")},
		"d/go.mod":      {Data: []byte("module d\n\ngo 1.11\n")},
		"broken/go.mod": {Data: []byte("not a go.mod\n")},
	}
	results, problems := Scan(context.Background(), fsys, goOnly{}, time.Now(), nil)
	if len(problems) != 1 {
		t.Errorf("problems = %v, want one for broken/go.mod", problems)
	}
	var got []string
	for _, r := range results {
		got = append(got, r.File)
	}
	// 1.24 ends first, then 1.25; 1.27 has no date yet and 1.11 matches no cycle: both last, by file.
	want := []string{"c/go.mod", "b/go.mod", "d/go.mod", "go.mod"}
	if len(got) != len(want) {
		t.Fatalf("files = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("files = %v, want %v", got, want)
		}
	}
}
