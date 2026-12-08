package sources

import (
	"bufio"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// Normalize turns a Git remote URL into host/owner/repo in lowercase, as INTERFACES.md C4 defines `repository`: no
// scheme, user info, credentials, port, trailing .git or /, and git@host:owner/repo written as host/owner/repo. A
// local path or file:// URL gives "".
func Normalize(remote string) string {
	remote = strings.TrimSpace(remote)
	var host, p string
	if !strings.Contains(remote, "://") {
		_, rest, ok := strings.Cut(remote, "@")
		if !ok {
			return "" // a local path
		}
		host, p, ok = strings.Cut(rest, ":")
		if !ok {
			return ""
		}
	} else {
		u, err := url.Parse(remote)
		if err != nil || u.Scheme == "file" {
			return ""
		}
		host, p = u.Hostname(), u.Path
	}
	p = strings.TrimSuffix(strings.Trim(p, "/"), ".git")
	if host == "" || p == "" {
		return ""
	}
	return strings.ToLower(host + "/" + p)
}

// Repository returns the normalised origin remote of the git root that contains dir, or "" when there is none. It
// reads .git/config locally; a worktree's .git file leads to the main repository's config.
func Repository(dir string) string {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return ""
	}
	for d := abs; ; d = filepath.Dir(d) {
		if config := gitConfig(filepath.Join(d, ".git")); config != "" {
			return Normalize(originURL(config))
		}
		if filepath.Dir(d) == d {
			return ""
		}
	}
}

// gitConfig returns the config file of a .git folder, or of the repository a .git file (worktree) points to.
func gitConfig(dotGit string) string {
	info, err := os.Stat(dotGit)
	switch {
	case err != nil:
		return ""
	case info.IsDir():
		return filepath.Join(dotGit, "config")
	}
	data, err := os.ReadFile(dotGit) //nolint:gosec // a .git file inside the folder the user asked to scan
	if err != nil {
		return ""
	}
	gitdir, ok := strings.CutPrefix(strings.TrimSpace(string(data)), "gitdir:")
	if !ok {
		return ""
	}
	gitdir = strings.TrimSpace(gitdir)
	if !filepath.IsAbs(gitdir) {
		gitdir = filepath.Join(filepath.Dir(dotGit), gitdir)
	}
	if common, err := os.ReadFile(filepath.Join(gitdir, "commondir")); err == nil { //nolint:gosec // see above
		c := strings.TrimSpace(string(common))
		if !filepath.IsAbs(c) {
			c = filepath.Join(gitdir, c)
		}
		gitdir = c
	}
	return filepath.Join(gitdir, "config")
}

// originURL returns the url of [remote "origin"] in a git config file, or "".
func originURL(config string) string {
	f, err := os.Open(config) //nolint:gosec // see gitConfig
	if err != nil {
		return ""
	}
	defer func() { _ = f.Close() }()
	in := false
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(line, "[") {
			in = strings.ReplaceAll(line, " ", "") == `[remote"origin"]`
			continue
		}
		if k, v, ok := strings.Cut(line, "="); in && ok && strings.TrimSpace(k) == "url" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
