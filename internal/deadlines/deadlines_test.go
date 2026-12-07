package deadlines

import (
	"os"
	"strings"
	"testing"

	_ "github.com/FarukValjevac/stackexpiry/internal/testkit" // blocks the network
)

func TestParse(t *testing.T) {
	data, err := os.ReadFile("testdata/deadlines.yaml")
	if err != nil {
		t.Fatal(err)
	}
	ds, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(ds) != 2 || ds[0].ID != "chrome-p256-ca" || ds[0].Kind != "distrust" || ds[1].Status != "draft" {
		t.Fatalf("got %+v", ds)
	}
	if got, want := ds[0].Affects(), "certificates: CA, ECDSA, P-256"; got != want {
		t.Errorf("Affects() = %q, want %q", got, want)
	}
}

func TestParseProblems(t *testing.T) {
	data, err := os.ReadFile("testdata/deadlines.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for name, tt := range map[string]struct{ old, new, want string }{
		"other schema":    {"schema_version: 1", "schema_version: 2", "schema_version 2"},
		"no kind":         {"    kind: distrust\n", "", "chrome-p256-ca: missing or invalid kind"},
		"http source":     {"https://csrc", "http://csrc", "nist-ir-8547-deprecated: missing or invalid source"},
		"not yaml at all": {"deadlines:", "deadlines: [", "yaml"},
	} {
		_, err := Parse([]byte(strings.Replace(string(data), tt.old, tt.new, 1)))
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: err = %v, want it to contain %q", name, err, tt.want)
		}
	}
}

func TestBuiltin(t *testing.T) {
	if _, err := Builtin(); err != nil {
		t.Fatal(err)
	}
}
