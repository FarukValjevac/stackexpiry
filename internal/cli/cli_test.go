package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/FarukValjevac/stackexpiry/internal/deadlines"
	"github.com/FarukValjevac/stackexpiry/internal/testkit"
)

// The repository a folder belongs to depends on the clone the tests run in; fix it for every test.
func init() { repository = func(string) string { return "github.com/example/scan-project" } }

func TestRun(t *testing.T) {
	now = func() time.Time { return time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC) }
	tests := []struct {
		name   string
		args   []string
		code   int
		stdout string
		stderr string
	}{
		{"version", []string{"--version"}, 0, "stackexpiry dev\n", ""},
		{"help", []string{"--help"}, 0, "Usage:", ""},
		{"scan without findings", []string{"scan", "--offline"}, 0, "No runtime versions found.", ""},
		{"scan with two missing folders", []string{"scan", "a", "b"}, 1, "", "no folder at b"},
		{"scan with a missing repos file", []string{"scan", "--repos", "testdata/nothing-here"}, 1, "", "nothing-here"},
		{"scan missing folder", []string{"scan", "testdata/nothing-here"}, 1, "", "no folder at testdata/nothing-here"},
		{"no command", nil, 2, "", "Usage:"},
		{"unknown command", []string{"frobnicate"}, 2, "", `unknown command "frobnicate"`},
		{"lookup source", []string{"lookup", "--offline", "node", "18"}, 0, "Source: https://endoflife.date/nodejs", ""},
		{"lookup data date", []string{"lookup", "--offline", "nodejs", "18"}, 0, "Data: built into stackexpiry", ""},
		{"lookup all cycles", []string{"lookup", "--offline", "python"}, 0, "Python", ""},
		{"lookup future date", []string{"lookup", "--offline", "nodejs", "26"}, 0, "2029-04-30  in 876 days", ""},
		{"lookup unknown cycle", []string{"lookup", "--offline", "nodejs", "99"}, 1, "", `Node.js has no release cycle "99"`},
		{"lookup unknown product", []string{"lookup", "--offline", "nosuchproduct"}, 1, "", "unknown product"},
		{"lookup without product", []string{"lookup"}, 2, "", "Usage:"},
		{"registry valid", []string{"registry", "check", "testdata/registry-valid"}, 0, "1 deadline files OK", ""},
		{
			"registry problem line",
			[]string{"registry", "check", "testdata/registry-broken"},
			1,
			"testdata/registry-broken/api/example-api.yaml: entries[0].source: must be an https link", "",
		},
		{"registry problem count", []string{"registry", "check", "testdata/registry-broken"}, 1, "2 problems", ""},
		{"registry missing folder", []string{"registry", "check", "testdata/nothing-here"}, 1, "", "no registry folder"},
		{"registry without check", []string{"registry"}, 2, "", "Usage:"},
		{"completion bash", []string{"completion", "bash"}, 0, "text json sarif markdown", ""},
		{"completion zsh", []string{"completion", "zsh"}, 0, "text json sarif markdown", ""},
		{"completion fish", []string{"completion", "fish"}, 0, "text json sarif markdown", ""},
		{"completion without shell", []string{"completion"}, 2, "", "Usage:"},
		{"completion for unknown shell", []string{"completion", "tcsh"}, 2, "", "Usage:"},
		{"completion for two shells", []string{"completion", "bash", "zsh"}, 2, "", "Usage:"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := Run(tt.args, &stdout, &stderr); code != tt.code {
				t.Errorf("exit code = %d, want %d", code, tt.code)
			}
			check(t, "stdout", stdout.String(), tt.stdout)
			check(t, "stderr", stderr.String(), tt.stderr)
		})
	}
}

// check fails when want is empty but got is not, or when got does not contain want.
func check(t *testing.T, stream, got, want string) {
	t.Helper()
	if want == "" && got != "" || !strings.Contains(got, want) {
		t.Errorf("%s = %q, want it to contain %q", stream, got, want)
	}
}

func TestLookupGolden(t *testing.T) {
	now = func() time.Time { return time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC) }
	var stdout, stderr bytes.Buffer
	if code := Run([]string{"lookup", "--offline", "nodejs", "18"}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code %d: %s", code, stderr.String())
	}
	// The date of the built-in data changes with every refresh.
	got := regexp.MustCompile(`as of \d{4}-\d{2}-\d{2}`).ReplaceAll(stdout.Bytes(), []byte("as of YYYY-MM-DD"))
	testkit.Golden(t, "testdata/lookup-nodejs-18.golden", got)
}

func TestScanGolden(t *testing.T) {
	now = func() time.Time { return time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC) }
	for _, tt := range []struct {
		name, golden string
		args         []string
		code         int
	}{
		{"default window", "scan-project.golden", []string{"testdata/scan-project"}, 0},
		{"no limit", "scan-project-all.golden", []string{"--lookahead", "all", "testdata/scan-project"}, 0},
		{"fail on ended versions", "scan-project.golden", []string{"--fail", "testdata/scan-project"}, 1},
		{"nothing due", "scan-later.golden", []string{"--fail", "testdata/scan-later"}, 0},
		{"json", "scan-project.json.golden", []string{"--format", "json", "testdata/scan-project"}, 0},
		{"sarif", "scan-project.sarif.golden", []string{"--format", "sarif", "testdata/scan-project"}, 0},
		{"markdown", "scan-project.md.golden", []string{"--format", "markdown", "testdata/scan-project"}, 0},
		{"two systems", "scan-two.golden", []string{"testdata/scan-project", "testdata/scan-later"}, 0},
		{"two systems json", "scan-two.json.golden", []string{"--format", "json", "testdata/scan-project", "testdata/scan-later"}, 0},
		{"json fails like text", "scan-project.json.golden", []string{"--format", "json", "--fail", "testdata/scan-project"}, 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			args := append([]string{"scan", "--offline"}, tt.args...)
			if code := Run(args, &stdout, &stderr); code != tt.code {
				t.Fatalf("exit code %d, want %d: %s", code, tt.code, stderr.String())
			}
			testkit.Golden(t, "testdata/"+tt.golden, stdout.Bytes())
		})
	}
}

func TestScanBadFormat(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := Run([]string{"scan", "--format", "xml", "."}, &stdout, &stderr); code != 2 || !strings.Contains(stderr.String(), "--format") {
		t.Errorf("exit code %d, stderr %q", code, stderr.String())
	}
}

func TestScanBadLookahead(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := Run([]string{"scan", "--lookahead", "soon", "."}, &stdout, &stderr); code != 2 || !strings.Contains(stderr.String(), "--lookahead") {
		t.Errorf("exit code %d, stderr %q; want 2 and a --lookahead message", code, stderr.String())
	}
}

func TestScanRepos(t *testing.T) {
	now = func() time.Time { return time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC) }
	repo := testkit.GitRepo(t, "testdata/scan-project")
	list := filepath.Join(t.TempDir(), "repos.txt")
	content := "# our systems\n\nfile://" + filepath.ToSlash(repo) + "\ntestdata/scan-later\nfile:///nothing-here\n"
	if err := os.WriteFile(list, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := Run([]string{"scan", "--offline", "--lookahead", "all", "--repos", list}, &stdout, &stderr)
	if code != 1 || !strings.Contains(stderr.String(), "cannot clone file:///nothing-here") {
		t.Errorf("exit code %d, stderr %q: want 1 and the failed clone named", code, stderr.String())
	}
	for _, want := range []string{"file://" + filepath.ToSlash(repo) + "/go.mod:3", "testdata/scan-later/"} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("stdout lacks %q:\n%s", want, stdout.String())
		}
	}
}

func TestDeadlinesCrypto(t *testing.T) {
	now = func() time.Time { return time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC) }
	data, err := os.ReadFile("../deadlines/testdata/deadlines.yaml")
	if err != nil {
		t.Fatal(err)
	}
	saved := cryptoDeadlines
	defer func() { cryptoDeadlines = saved }()
	cryptoDeadlines = func() ([]deadlines.Deadline, string, error) {
		ds, err := deadlines.Parse(data)
		return ds, "v9.9.9", err
	}
	for _, tt := range []struct{ golden, lookahead string }{{"deadlines-crypto.golden", "all"}, {"deadlines-crypto-1y.golden", "1y"}} {
		var stdout, stderr bytes.Buffer
		if code := Run([]string{"deadlines", "--lookahead", tt.lookahead, "crypto"}, &stdout, &stderr); code != 0 {
			t.Fatalf("exit code %d: %s", code, stderr.String())
		}
		testkit.Golden(t, "testdata/"+tt.golden, stdout.Bytes())
	}
	var stdout, stderr bytes.Buffer
	if code := Run([]string{"deadlines", "ai"}, &stdout, &stderr); code != 2 {
		t.Errorf("unknown area: exit code %d, want 2", code)
	}
}

func TestReport(t *testing.T) {
	now = func() time.Time { return time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC) }
	var stdout, stderr bytes.Buffer
	args := []string{"report", "--lookahead", "1y", "../joint/testdata/stackexpiry.json", "../joint/testdata/pq-readiness.json"}
	if code := Run(args, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code %d: %s", code, stderr.String())
	}
	for _, want := range []string{"## Due now", "## Timeline", "Go 1.24 end of life", "## Per system"} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("report lacks %q", want)
		}
	}
	stderr.Reset()
	if code := Run([]string{"report", "testdata/scan-project/go.mod"}, &stdout, &stderr); code != 1 || !strings.Contains(stderr.String(), "go.mod") {
		t.Errorf("not JSON: exit code %d, stderr %q", code, stderr.String())
	}
}
