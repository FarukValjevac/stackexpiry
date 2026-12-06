package testkit

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// recorder catches failures so the helper's own failures can be tested.
type recorder struct {
	testing.TB
	msg string
}

func (r *recorder) Helper()                   {}
func (r *recorder) Errorf(f string, a ...any) { r.msg = fmt.Sprintf(f, a...) }
func (r *recorder) Fatalf(f string, a ...any) { r.msg = fmt.Sprintf(f, a...) }

func TestGoldenMatches(t *testing.T) {
	t.Setenv(UpdateEnv, "") // compare mode, even when the suite runs with UPDATE_GOLDEN=1
	path := filepath.Join(t.TempDir(), "out.golden")
	if err := os.WriteFile(path, []byte("a\nb\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	r := &recorder{TB: t}
	Golden(r, path, []byte("a\nb\n"))
	if r.msg != "" {
		t.Errorf("unexpected failure: %s", r.msg)
	}
}

func TestGoldenMismatchShowsDiff(t *testing.T) {
	t.Setenv(UpdateEnv, "") // compare mode, even when the suite runs with UPDATE_GOLDEN=1
	path := filepath.Join(t.TempDir(), "out.golden")
	if err := os.WriteFile(path, []byte("a\nb\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	r := &recorder{TB: t}
	Golden(r, path, []byte("a\nc\n"))
	for _, want := range []string{"line 2", `want: "b"`, `got:  "c"`, UpdateEnv + "=1"} {
		if !strings.Contains(r.msg, want) {
			t.Errorf("message %q does not contain %q", r.msg, want)
		}
	}
}

func TestGoldenMissingFile(t *testing.T) {
	t.Setenv(UpdateEnv, "") // compare mode, even when the suite runs with UPDATE_GOLDEN=1
	r := &recorder{TB: t}
	Golden(r, filepath.Join(t.TempDir(), "missing.golden"), []byte("x"))
	if !strings.Contains(r.msg, UpdateEnv+"=1 to create it") {
		t.Errorf("message %q does not explain how to create the file", r.msg)
	}
}

func TestGoldenUpdateWritesFile(t *testing.T) {
	t.Setenv(UpdateEnv, "1")
	path := filepath.Join(t.TempDir(), "sub", "out.golden")
	Golden(t, path, []byte("new\n"))
	got, err := os.ReadFile(path)
	if err != nil || string(got) != "new\n" {
		t.Errorf("file = %q, %v; want %q", got, err, "new\n")
	}
}

func TestNetworkIsBlocked(t *testing.T) {
	resp, err := http.Get("https://endoflife.date/api/nodejs.json")
	if err == nil {
		_ = resp.Body.Close()
	}
	if err == nil || !strings.Contains(err.Error(), "tests must not use the network") {
		t.Errorf("err = %v, want the offline message", err)
	}
}
