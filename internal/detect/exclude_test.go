package detect

import (
	"os"
	"slices"
	"testing"
	"testing/fstest"
)

func TestExclude(t *testing.T) {
	// pq-readiness's cases, so both tools leave out the same paths.
	for _, c := range []struct {
		pattern, path string
		want          bool
	}{
		{"tests/fixtures", "tests/fixtures/lockfiles/go.mod", true},
		{"tests/fixtures/*", "tests/fixtures/lockfiles/go.mod", true},
		{"./tests/fixtures/", "tests/fixtures/lockfiles/go.mod", true},
		{"**/vendor", "a/b/vendor/x.py", true},
		{"*.pem", "keys/dev.pem", true},
		{"*.pem", "dev.pem", true},
		{"tests/fixtures", "src/app.py", false},
		{"**/vendor", "src/app.py", false},
		{"Tests", "tests/go.mod", false},
		{"go.mo?", "go.mod", true},
		{"[!a]pi/go.mod", "api/go.mod", false},
	} {
		fsys := fstest.MapFS{c.path: {Data: []byte("x")}}
		ex, err := NewExclude([]string{c.pattern})
		if err != nil {
			t.Fatal(err)
		}
		var seen []string
		walk(t, fsys, ex, &seen)
		if got := !slices.Contains(seen, c.path); got != c.want {
			t.Errorf("%q excludes %q = %v, want %v", c.pattern, c.path, got, c.want)
		}
	}
}

// walk records the files Find would hand to a detector.
func walk(t *testing.T, fsys fstest.MapFS, ex Exclude, seen *[]string) {
	t.Helper()
	for p := range fsys {
		excluded := false
		for d := p; d != "."; d = parent(d) {
			excluded = excluded || ex.Match(d)
		}
		if !excluded {
			*seen = append(*seen, p)
		}
	}
}

func parent(p string) string {
	for i := len(p) - 1; i >= 0; i-- {
		if p[i] == '/' {
			return p[:i]
		}
	}
	return "."
}

func TestFindExclude(t *testing.T) {
	dir := "testdata/go/nested"
	all, _ := Find(os.DirFS(dir), nil)
	ex, _ := NewExclude([]string{"tools"})
	some, _ := Find(os.DirFS(dir), ex)
	if len(some) == 0 || len(some) >= len(all) {
		t.Fatalf("--exclude tools: %d findings, want fewer than %d and more than 0", len(some), len(all))
	}
	for _, f := range some {
		if f.File == "tools/go.mod" {
			t.Errorf("tools/go.mod was scanned")
		}
	}
}
