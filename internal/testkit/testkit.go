// Package testkit holds the helpers every test in stackexpiry shares.
//
// Importing it also blocks network access through http.DefaultTransport: tests run offline and use recorded
// data from testdata/ instead.
package testkit

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// UpdateEnv is the environment variable that makes Golden rewrite golden files: UPDATE_GOLDEN=1 go test ./...
const UpdateEnv = "UPDATE_GOLDEN"

func init() {
	http.DefaultTransport = offline{}
}

type offline struct{}

func (offline) RoundTrip(r *http.Request) (*http.Response, error) {
	return nil, errors.New("tests must not use the network (" + r.Method + " " + r.URL.String() +
		"): use recorded data in testdata/")
}

// Golden compares got with the file at path. With UPDATE_GOLDEN=1 set, it writes got to path instead.
func Golden(t testing.TB, path string, got []byte) {
	t.Helper()
	if os.Getenv(UpdateEnv) != "" {
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, got, 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path) //nolint:gosec // the path comes from the test, not from user input
	if err != nil {
		t.Fatalf("%v\nrun with %s=1 to create it", err, UpdateEnv)
		return
	}
	if !bytes.Equal(got, want) {
		t.Errorf("%s does not match (run with %s=1 to update it):\n%s", path, UpdateEnv, diff(string(want), string(got)))
	}
}

// diff shows the first line where want and got differ, with its line number.
func diff(want, got string) string {
	w, g := strings.Split(want, "\n"), strings.Split(got, "\n")
	for i := 0; i < len(w) || i < len(g); i++ {
		var wl, gl string
		if i < len(w) {
			wl = w[i]
		}
		if i < len(g) {
			gl = g[i]
		}
		if wl != gl || i >= len(w) || i >= len(g) {
			return fmt.Sprintf("line %d\n- want: %q\n+ got:  %q", i+1, wl, gl)
		}
	}
	return ""
}
