package detect

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/FarukValjevac/stackexpiry/internal/testkit"
)

// TestSamples runs Find on every sample project in testdata/<detector>/<sample>/ and compares the findings with
// expected.json next to them. Samples whose name starts with "broken" are tested in TestBroken.
func TestSamples(t *testing.T) {
	samples, err := filepath.Glob("testdata/*/*")
	if err != nil || len(samples) == 0 {
		t.Fatalf("no samples: %v", err)
	}
	for _, dir := range samples {
		if strings.HasPrefix(filepath.Base(dir), "broken") {
			continue
		}
		t.Run(dir, func(t *testing.T) {
			findings, problems := Find(os.DirFS(dir), nil)
			if len(problems) > 0 {
				t.Fatalf("problems: %v", problems)
			}
			findings = slices.DeleteFunc(findings, func(f Finding) bool { return f.File == "expected.json" }) // the golden file itself
			if findings == nil {
				findings = []Finding{}
			}
			var got bytes.Buffer
			enc := json.NewEncoder(&got)
			enc.SetEscapeHTML(false) // keep >= and < readable
			enc.SetIndent("", "  ")
			if err := enc.Encode(findings); err != nil {
				t.Fatal(err)
			}
			testkit.Golden(t, filepath.Join(dir, "expected.json"), got.Bytes())
		})
	}
}

func TestBroken(t *testing.T) {
	for dir, file := range map[string]string{"testdata/dotnet/broken": "global.json", "testdata/php/broken": "composer.json", "testdata/rust/broken": "rust-toolchain.toml", "testdata/go/broken": "go.mod", "testdata/node/broken": "package.json", "testdata/python/broken": "pyproject.toml"} {
		findings, problems := Find(os.DirFS(dir), nil)
		if len(findings) != 0 || len(problems) != 1 || !strings.Contains(problems[0].Error(), file) {
			t.Errorf("%s: findings %v, problems %v; want one problem naming %s", dir, findings, problems, file)
		}
	}
}
