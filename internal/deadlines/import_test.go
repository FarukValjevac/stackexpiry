package deadlines

import (
	"context"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/FarukValjevac/stackexpiry/internal/testkit"
)

func TestImport(t *testing.T) {
	current, err := os.ReadFile("testdata/deadlines.yaml")
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"v2.0.0": strings.Replace(string(current), "schema_version: 1", "schema_version: 2", 1), // a format this stackexpiry cannot read
		"v1.2.0": string(current),
		"v1.1.0": "- id: chrome-p256-ca\n  title: before the shared format\n", // a bare list, no schema_version
	}
	releases := `[{"tag_name":"v2.1.0-rc1","prerelease":true},{"tag_name":"v2.0.0"},{"tag_name":"v1.2.0"},{"tag_name":"v1.1.0"}]`
	client := testkit.Serve(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/releases" {
			_, _ = w.Write([]byte(releases))
			return
		}
		f, ok := files[strings.TrimPrefix(r.URL.Path, "/file/")]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(f))
	}))
	ReleasesURL, FileURL = "https://test/releases", "https://test/file/%s"

	data, tag, err := Import(context.Background(), client)
	if err != nil || tag != "v1.2.0" {
		t.Fatalf("tag %q, err %v: want the newest readable release v1.2.0", tag, err)
	}
	stored := File(data, tag)
	if !strings.Contains(string(stored), "# source: v1.2.0\n") {
		t.Errorf("header missing:\n%s", stored)
	}
	if ds, err := Parse(stored); err != nil || len(ds) != 2 {
		t.Errorf("stored file: %d deadlines, %v", len(ds), err)
	}

	delete(files, "v1.2.0")
	if _, _, err := Import(context.Background(), client); err == nil || !strings.Contains(err.Error(), "v2.0.0: schema_version 2") {
		t.Errorf("err = %v, want every skipped release named", err)
	}
}
