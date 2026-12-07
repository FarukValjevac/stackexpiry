package sources

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/FarukValjevac/stackexpiry/internal/testkit"
)

func TestReadList(t *testing.T) {
	got, err := ReadList(strings.NewReader("# systems\n\n  api  \nhttps://github.com/o/r\n#gone\n"))
	if err != nil || !slices.Equal(got, []string{"api", "https://github.com/o/r"}) {
		t.Errorf("got %q, %v", got, err)
	}
}

func TestIsGit(t *testing.T) {
	for entry, want := range map[string]bool{
		"https://github.com/o/r": true, "git@github.com:o/r.git": true, "file:///tmp/r": true, "services/api": false, ".": false,
	} {
		if IsGit(entry) != want {
			t.Errorf("IsGit(%q) = %v, want %v", entry, !want, want)
		}
	}
}

func TestFetch(t *testing.T) {
	repo := "file://" + testkit.GitRepo(t, "../cli/testdata/scan-project")
	srcs, errs := Fetch(context.Background(), []string{".", repo, "nothing-here"}, t.TempDir())
	if len(srcs) != 2 || srcs[0].Dir != "." || srcs[1].Name != repo || len(errs) != 1 {
		t.Fatalf("srcs %+v, errs %v", srcs, errs)
	}
}
