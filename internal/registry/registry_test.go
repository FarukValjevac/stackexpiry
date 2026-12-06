package registry

import (
	"strings"
	"testing"
	"testing/fstest"
	"time"

	_ "github.com/FarukValjevac/stackexpiry/internal/testkit" // blocks the network
)

// validHead is everything before the entries of valid; validEntry is its one entry.
var validHead, validEntry, _ = strings.Cut(valid, "entries:\n")

const valid = `product: example-api
title: Example API
match:
  - "example-api@v1"
entries:
  - version: "v1"
    date: 2027-01-31
    status: retirement
    source: https://example.com/changelog/v1-sunset
    fix: Move to v2.
    last_verified: 2026-12-05
`

func init() { Now = func() time.Time { return time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC) } }

func load1(path, content string) ([]File, []Problem) {
	return Load(fstest.MapFS{path: {Data: []byte(content)}})
}

func TestValidFile(t *testing.T) {
	files, problems := load1("api-versions/example-api.yaml", valid)
	if len(problems) != 0 {
		t.Fatalf("problems: %v", problems)
	}
	f := files[0]
	e := f.Entries[0]
	if f.Area != "api-versions" || f.Title != "Example API" || f.Match[0] != "example-api@v1" {
		t.Errorf("file = %+v", f)
	}
	if e.Date.Format(time.DateOnly) != "2027-01-31" || e.Status != "retirement" || e.LastVerified.IsZero() {
		t.Errorf("entry = %+v", e)
	}
}

func TestQuotedDate(t *testing.T) {
	_, problems := load1("api/example-api.yaml", strings.Replace(valid, "date: 2027-01-31", `date: "2027-01-31"`, 1))
	if len(problems) != 0 {
		t.Errorf("a quoted date should load: %v", problems)
	}
}

func TestProblems(t *testing.T) {
	tests := []struct {
		name, path, content, want string
	}{
		{
			"wrong product name", "api/example-api.yaml", strings.Replace(valid, "product: example-api", "product: other", 1),
			`api/example-api.yaml: product: must match the file name "example-api"`,
		},
		{
			"bad product name", "api/Example_API.yaml", strings.Replace(valid, "product: example-api", "product: Example_API", 1),
			"product: use lowercase letters",
		},
		{"missing title", "api/example-api.yaml", strings.Replace(valid, "title: Example API\n", "", 1), "title: required"},
		{"no match", "api/example-api.yaml", strings.Replace(valid, "match:\n  - \"example-api@v1\"\n", "", 1), "match: list at least one"},
		{"unknown field", "api/example-api.yaml", strings.Replace(valid, "title:", "titel:", 1), "field titel not found"},
		{
			"not https", "api/example-api.yaml", strings.Replace(valid, "https://example.com", "http://example.com", 1),
			"entries[0].source: must be an https link",
		},
		{
			"no source", "api/example-api.yaml", strings.Replace(valid, "    source: https://example.com/changelog/v1-sunset\n", "", 1),
			"entries[0].source: must be an https link",
		},
		{
			"unknown status", "api/example-api.yaml", strings.Replace(valid, "status: retirement", "status: gone", 1),
			"entries[0].status: must be one of announced, deprecation, retirement, distrust",
		},
		{"no date", "api/example-api.yaml", strings.Replace(valid, "    date: 2027-01-31\n", "", 1), "entries[0].date: required"},
		{"bad date", "api/example-api.yaml", strings.Replace(valid, "date: 2027-01-31", "date: soon", 1), `"soon" is not a date: write it as YYYY-MM-DD`},
		{
			"verified in the future", "api/example-api.yaml", strings.Replace(valid, "last_verified: 2026-12-05", "last_verified: 2027-01-01", 1),
			"entries[0].last_verified: is in the future",
		},
		{"no fix", "api/example-api.yaml", strings.Replace(valid, "    fix: Move to v2.\n", "", 1), "entries[0].fix: required"},
		{
			"duplicate version", "api/example-api.yaml", valid + validEntry,
			`entries[1].version: "v1" is already in entries[0]`,
		},
		{"no entries", "api/example-api.yaml", validHead, "entries: list at least one"},
		{"yml extension", "api/example-api.yml", valid, "deadline files go in <area>/<product>.yaml"},
		{"not in an area", "example-api.yaml", valid, "deadline files go in <area>/<product>.yaml"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			files, problems := load1(tt.path, tt.content)
			if len(files) != 0 {
				t.Errorf("invalid file was returned as valid")
			}
			var all []string
			for _, p := range problems {
				all = append(all, p.String())
			}
			if !strings.Contains(strings.Join(all, "\n"), tt.want) {
				t.Errorf("problems %q do not contain %q", all, tt.want)
			}
		})
	}
}

func TestAllProblemsAtOnce(t *testing.T) {
	broken := "product: wrong\nentries:\n  - version: v1\n    status: gone\n"
	_, problems := load1("api/example-api.yaml", broken)
	fields := map[string]bool{}
	for _, p := range problems {
		fields[p.Field] = true
	}
	for _, f := range []string{"product", "title", "match", "entries[0].date", "entries[0].status", "entries[0].source", "entries[0].fix", "entries[0].last_verified"} {
		if !fields[f] {
			t.Errorf("no problem reported for %s; got %v", f, problems)
		}
	}
}

func TestOtherFilesIgnored(t *testing.T) {
	files, problems := Load(fstest.MapFS{
		"README.md":            {Data: []byte("# Registry")},
		"api/example-api.yaml": {Data: []byte(valid)},
		"api/notes.txt":        {Data: []byte("x")},
		"ci/example-api.yaml":  {Data: []byte(valid)}, // same product in another area is fine
	})
	if len(problems) != 0 || len(files) != 2 {
		t.Errorf("files %d, problems %v; want 2 files, no problems", len(files), problems)
	}
}
