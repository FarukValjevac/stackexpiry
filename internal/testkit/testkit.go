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
	"net/http/httptest"
	"os"
	"os/exec"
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

// GitRepo copies the folder src into a new Git repository with one commit and returns its path. It needs git and
// no network, so tests can clone it with a file:// URL.
func GitRepo(t testing.TB, src string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(src)); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"init", "--quiet"},
		{"add", "."},
		{"-c", "user.name=test", "-c", "user.email=test@example.com", "commit", "--quiet", "-m", "test"},
	} {
		cmd := exec.Command("git", args...) //nolint:gosec // fixed arguments in a test helper
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	return dir
}

// Serve returns an HTTP client whose requests h answers in-process. CI runs the tests without any network,
// loopback included, so tests use this instead of a local server.
func Serve(h http.Handler) *http.Client {
	return &http.Client{Transport: handler{h}}
}

type handler struct{ h http.Handler }

func (t handler) RoundTrip(r *http.Request) (*http.Response, error) {
	rec := httptest.NewRecorder()
	t.h.ServeHTTP(rec, r)
	return rec.Result(), nil
}
