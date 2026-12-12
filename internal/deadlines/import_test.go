package deadlines

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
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
		"v1.2.1": string(current),                                                               // the same file as v1.2.0
		"v1.2.0": string(current),
		"v1.1.0": "- id: chrome-p256-ca\n  title: before the shared format\n", // a bare list, no schema_version
	}
	releases := `[{"tag_name":"v2.1.0-rc1","prerelease":true},{"tag_name":"v2.0.0"},{"tag_name":"v1.2.1"},{"tag_name":"v1.2.0"},{"tag_name":"v1.1.0"}]`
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
		t.Fatalf("tag %q, err %v: want v1.2.0, the first release with the newest readable file", tag, err)
	}
	stored := File(data, tag)
	sum := sha256.Sum256(current)
	if header := "# source: v1.2.0\n# sha256: " + hex.EncodeToString(sum[:]) + "\n"; !strings.Contains(string(stored), header+string(current)) {
		t.Errorf("want the header to end with\n%sfollowed by the file unchanged, got:\n%s", header, stored)
	}
	if ds, err := Parse(stored); err != nil || len(ds) != 2 {
		t.Errorf("stored file: %d deadlines, %v", len(ds), err)
	}

	delete(files, "v1.2.0")
	delete(files, "v1.2.1")
	if _, _, err := Import(context.Background(), client); err == nil || !strings.Contains(err.Error(), "v2.0.0: schema_version 2") {
		t.Errorf("err = %v, want every skipped release named", err)
	}
}
