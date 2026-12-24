package cli

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/FarukValjevac/stackexpiry/internal/testkit"
)

// cleared is text as the progress line, followed by what removes it.
func cleared(text string) string {
	return text + "\r" + strings.Repeat(" ", len(text)) + "\r"
}

// emptyCache points the user's cache folder at an empty one, so the endoflife.date data comes from the built-in
// snapshot on every machine.
func emptyCache(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	for _, name := range []string{"XDG_CACHE_HOME", "HOME", "LocalAppData"} { // Linux, macOS, Windows
		t.Setenv(name, dir)
	}
}

// reposList writes a --repos file with a repository that works, a folder and a repository that does not exist.
func reposList(t *testing.T) string {
	t.Helper()
	repo := testkit.GitRepo(t, "testdata/scan-project")
	list := filepath.Join(t.TempDir(), "repos.txt")
	content := "file://" + filepath.ToSlash(repo) + "\ntestdata/scan-later\nfile:///nothing-here\n"
	if err := os.WriteFile(list, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return list
}

// onTerminal makes every writer count as a terminal for one test.
func onTerminal(t *testing.T) {
	t.Helper()
	saved := terminal
	t.Cleanup(func() { terminal = saved })
	terminal = func(io.Writer) bool { return true }
}

// Both streams go to one buffer, as in a terminal, so the test sees what is cleared before what.
func TestScanProgressOnTerminal(t *testing.T) {
	emptyCache(t)
	onTerminal(t)
	var screen bytes.Buffer
	if code := Run([]string{"scan", "--no-color", "--repos", reposList(t)}, &screen, &screen); code != 1 {
		t.Fatalf("exit code %d, want 1 for the failed clone:\n%s", code, screen.String())
	}
	got := screen.String()
	start := cleared("fetching 1/2 repositories") + cleared("fetching 2/2 repositories") +
		"warning: cannot clone file:///nothing-here: "
	if !strings.HasPrefix(got, start) {
		t.Errorf("got:\n%q\nwant it to start with:\n%q", got, start)
	}
	report := cleared("reading endoflife.date") + "End of life  "
	if i := strings.Index(got, report); i < 0 || strings.Contains(got[i+len(report):], "\r") {
		t.Errorf("got:\n%q\nwant %q and no progress after it", got, report)
	}
	if strings.Contains(got, "\x1b") {
		t.Errorf("got:\n%q\nwant no escape codes with --no-color", got)
	}
}

func TestScanProgressOffline(t *testing.T) {
	onTerminal(t)
	var stdout, stderr bytes.Buffer
	if code := Run([]string{"scan", "--offline", "testdata/scan-project"}, &stdout, &stderr); code != 0 || stderr.Len() != 0 {
		t.Errorf("exit code %d, stderr %q; want 0 and nothing to wait for", code, stderr.String())
	}
}

func TestScanNoProgressInFile(t *testing.T) {
	emptyCache(t)
	stderr, err := os.Create(filepath.Join(t.TempDir(), "stderr.txt"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = stderr.Close() }()
	if code := Run([]string{"scan", "--repos", reposList(t)}, io.Discard, stderr); code != 1 {
		t.Fatalf("exit code %d, want 1 for the failed clone", code)
	}
	got, err := os.ReadFile(stderr.Name())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(got, []byte("warning: cannot clone ")) || bytes.ContainsAny(got, "\r\x1b") || bytes.Contains(got, []byte("endoflife.date")) {
		t.Errorf("stderr = %q, want only the warning", got)
	}
}

func TestProgressOffWritesNothing(t *testing.T) {
	var out bytes.Buffer
	p := newProgress(&out)
	p.show("fetching 1/2 repositories")
	p.clear()
	if out.Len() != 0 {
		t.Errorf("wrote %q, want no bytes", out.String())
	}
}
