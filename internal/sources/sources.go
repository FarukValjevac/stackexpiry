// Package sources turns what the user names to scan (folders, Git URLs, a list file) into local folders.
package sources

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// Source is one system to scan: Name is how the user named it, Dir is the local folder that holds it. Repository is
// the normalised clone URL (host/owner/repo) of a Git URL; for a folder it is empty, see Repository.
type Source struct {
	Name       string
	Dir        string
	Repository string
}

// ReadList reads one folder or Git URL per line; blank lines and lines starting with # are skipped.
func ReadList(r io.Reader) ([]string, error) {
	var entries []string
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		if line := strings.TrimSpace(sc.Text()); line != "" && !strings.HasPrefix(line, "#") {
			entries = append(entries, line)
		}
	}
	return entries, sc.Err()
}

// IsGit reports whether an entry is a Git URL rather than a folder.
func IsGit(entry string) bool {
	return strings.Contains(entry, "://") || strings.HasPrefix(entry, "git@")
}

// Fetch makes every entry available as a local folder. Git URLs are cloned shallow into tmp; folders are used as
// they are. An entry that fails is returned in errs and left out; the others go on. Before each clone, cloning gets its
// number and how many Git URLs there are.
func Fetch(ctx context.Context, entries []string, tmp string, cloning func(n, total int)) (srcs []Source, errs []error) {
	n, total := 0, 0
	for _, e := range entries {
		if IsGit(e) {
			total++
		}
	}
	for i, e := range entries {
		if !IsGit(e) {
			if info, err := os.Stat(e); err != nil || !info.IsDir() {
				errs = append(errs, fmt.Errorf("no folder at %s", e))
				continue
			}
			srcs = append(srcs, Source{Name: e, Dir: e}) // Repository: the caller reads it with Repository(Dir)
			continue
		}
		n++
		cloning(n, total)
		dir := filepath.Join(tmp, strconv.Itoa(i))
		// The URL is the user's own input and is passed after "--", so git cannot read it as an option.
		cmd := exec.CommandContext(ctx, "git", "clone", "--depth", "1", "--quiet", "--", e, dir) //nolint:gosec // see above
		cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
		if out, err := cmd.CombinedOutput(); err != nil {
			errs = append(errs, fmt.Errorf("cannot clone %s: %s", e, strings.TrimSpace(string(out))))
			continue
		}
		srcs = append(srcs, Source{Name: e, Dir: dir, Repository: Normalize(e)})
	}
	return srcs, errs
}
