package sources

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNormalize(t *testing.T) {
	// The same cases as pq-readiness, so both tools write the same name (INTERFACES.md C4).
	for in, want := range map[string]string{ //nolint:gosec // made-up credentials: the test checks they are dropped
		"https://github.com/Owner/Repo.git":                    "github.com/owner/repo",
		"https://user:secret@github.com:443/owner/repo/":       "github.com/owner/repo",
		"git@github.com:owner/repo.git":                        "github.com/owner/repo",
		"ssh://git@gitlab.example.org:2222/group/sub/repo.git": "gitlab.example.org/group/sub/repo",
		"/srv/git/repo.git":                                    "",
		"file:///srv/git/repo.git":                             "",
		"../repo":                                              "",
	} {
		if got := Normalize(in); got != want {
			t.Errorf("Normalize(%q) = %q, want %q", in, got, want)
		}
	}
}

func write(t *testing.T, path, data string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestRepository(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "main", ".git", "config"),
		"[core]\n\tbare = false\n[remote \"upstream\"]\n\turl = https://github.com/other/fork\n[remote \"origin\"]\n\turl = git@github.com:Owner/App.git\n")
	write(t, filepath.Join(root, "main", ".git", "worktrees", "wt", "commondir"), "../..\n")
	write(t, filepath.Join(root, "wt", ".git"), "gitdir: "+filepath.Join(root, "main", ".git", "worktrees", "wt")+"\n")
	write(t, filepath.Join(root, "noorigin", ".git", "config"), "[remote \"upstream\"]\n\turl = https://github.com/other/fork\n")
	write(t, filepath.Join(root, "main", "api", "go.mod"), "module api\n")

	for dir, want := range map[string]string{
		"main":     "github.com/owner/app",
		"main/api": "github.com/owner/app", // a subfolder: the git root that contains it
		"wt":       "github.com/owner/app", // a worktree: the main repository's config
		"noorigin": "",                     // another remote is not used
	} {
		if got := Repository(filepath.Join(root, dir)); got != want {
			t.Errorf("Repository(%s) = %q, want %q", dir, got, want)
		}
	}
}
