package detect

import (
	"regexp"
	"strings"
)

// rubyVersionFile reads .ruby-version (rbenv, rvm, chruby): 3.3.0, or ruby-3.3.0 with the interpreter's name.
type rubyVersionFile struct{}

var rubyPatch = regexp.MustCompile(`-p\d+$`)

func (rubyVersionFile) Match(name string) bool { return name == ".ruby-version" }

func (rubyVersionFile) Detect(file string, data []byte) ([]Finding, error) {
	value, line := firstLine(data)
	if value == "" {
		return nil, nil
	}
	version := Pinned(rubyPatch.ReplaceAllString(strings.TrimPrefix(value, "ruby-"), ""))
	return []Finding{pinnedFinding("ruby", value, version, file, line)}, nil
}

// gemfile reads a literal Ruby version or constraint from a Bundler Gemfile without evaluating Ruby.
type gemfile struct{}

var (
	gemfileRuby       = regexp.MustCompile(`^\s*ruby\s+(?:"([^"\n]+)"|'([^'\n]+)')\s*(?:#.*)?$`)
	gemfileConstraint = regexp.MustCompile(`^(?:~>|>=|<=|!=|=|>|<)\s*\d+(?:\.\d+)*$`)
)

func (gemfile) Match(name string) bool { return name == "Gemfile" }

func (gemfile) Detect(file string, data []byte) ([]Finding, error) {
	for i, l := range strings.Split(string(data), "\n") {
		m := gemfileRuby.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		value := m[1] + m[2] // Only one quote style can match.
		if version := Pinned(value); version != "" {
			return []Finding{pinnedFinding("ruby", value, version, file, i+1)}, nil
		}
		if gemfileConstraint.MatchString(strings.TrimSpace(value)) {
			f := Finding{Product: "ruby", Value: value, Version: Lowest(value), File: file, Line: i + 1}
			if f.Version != "" {
				f.Confidence = Range
			}
			return []Finding{f}, nil
		}
	}
	return nil, nil
}
