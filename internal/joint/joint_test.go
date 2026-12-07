package joint

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/FarukValjevac/stackexpiry/internal/deadlines"
	"github.com/FarukValjevac/stackexpiry/internal/testkit"
)

var now = time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)

func load(t *testing.T, name string) Input {
	t.Helper()
	data, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	in, err := Parse(name, data)
	if err != nil {
		t.Fatal(err)
	}
	return in
}

func TestMarkdown(t *testing.T) {
	data, err := os.ReadFile("../deadlines/testdata/deadlines.yaml")
	if err != nil {
		t.Fatal(err)
	}
	crypto, err := deadlines.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	r := Build([]Input{load(t, "stackexpiry.json"), load(t, "pq-readiness.json")}, crypto, now)
	var out bytes.Buffer
	if err := r.Markdown(&out, time.Time{}); err != nil {
		t.Fatal(err)
	}
	testkit.Golden(t, "testdata/report.md.golden", out.Bytes())
}

func TestParseProblems(t *testing.T) {
	for name, tt := range map[string]struct{ data, want string }{
		"other tool":   {`{"schema_version": 1, "tool": "trivy", "items": []}`, `tool "trivy"`},
		"other schema": {`{"schema_version": 2, "tool": "stackexpiry", "items": []}`, "schema_version 2"},
		"not json":     {`items:`, "invalid character"},
	} {
		if _, err := Parse("f.json", []byte(tt.data)); err == nil || !strings.Contains(err.Error(), tt.want) ||
			!strings.HasPrefix(err.Error(), "f.json: ") {
			t.Errorf("%s: err = %v, want the file and %q", name, err, tt.want)
		}
	}
}
