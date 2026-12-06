package detect

import (
	"encoding/json"
	"os"
	"path/filepath"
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
			findings, problems := Find(os.DirFS(dir))
			if len(problems) > 0 {
				t.Fatalf("problems: %v", problems)
			}
			got, err := json.MarshalIndent(findings, "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			testkit.Golden(t, filepath.Join(dir, "expected.json"), append(got, '\n'))
		})
	}
}

func TestBroken(t *testing.T) {
	findings, problems := Find(os.DirFS("testdata/go/broken"))
	if len(findings) != 0 || len(problems) != 1 || !strings.Contains(problems[0].Error(), "go.mod") {
		t.Errorf("findings %v, problems %v; want one problem naming go.mod", findings, problems)
	}
}
