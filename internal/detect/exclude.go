package detect

import (
	"fmt"
	"regexp"
	"strings"
)

// Exclude holds the --exclude patterns. The rules are pq-readiness's, so both tools leave out the same files: a
// pattern is matched against the whole path relative to the scanned folder, with / as the separator; * and ** match
// any characters, / included, ? matches one character and [...] a set, as in Python's fnmatchcase. A pattern that
// matches a folder excludes everything under it. A leading ./ and a trailing / are ignored; case matters.
type Exclude []*regexp.Regexp

// NewExclude compiles the patterns.
func NewExclude(patterns []string) (Exclude, error) {
	var ex Exclude
	for _, p := range patterns {
		p = strings.TrimSuffix(strings.TrimPrefix(p, "./"), "/")
		re, err := regexp.Compile("^" + globRegexp(p) + "$")
		if err != nil {
			return nil, fmt.Errorf("--exclude %q: %w", p, err)
		}
		ex = append(ex, re)
	}
	return ex, nil
}

// globRegexp turns a glob into a regular expression the way fnmatch does.
func globRegexp(glob string) string {
	var b strings.Builder
	for i := 0; i < len(glob); i++ {
		switch c := glob[i]; c {
		case '*':
			b.WriteString(".*")
		case '?':
			b.WriteString(".")
		case '[':
			end := strings.IndexByte(glob[i+1:], ']')
			if end < 0 {
				b.WriteString(`\[`) // no closing bracket: a literal [
				continue
			}
			set := glob[i+1 : i+1+end]
			if strings.HasPrefix(set, "!") {
				set = "^" + set[1:]
			}
			b.WriteString("[" + strings.ReplaceAll(set, `\`, `\\`) + "]")
			i += end + 1
		default:
			b.WriteString(regexp.QuoteMeta(string(c)))
		}
	}
	return b.String()
}

// Match reports whether a path, relative to the scanned folder with / as the separator, is excluded.
func (ex Exclude) Match(p string) bool {
	for _, re := range ex {
		if re.MatchString(p) {
			return true
		}
	}
	return false
}
