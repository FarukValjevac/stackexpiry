package detect

import "strings"

// rubyVersionFile reads .ruby-version (rbenv, rvm, chruby): 3.3.0, or ruby-3.3.0 with the interpreter's name.
type rubyVersionFile struct{}

func (rubyVersionFile) Match(name string) bool { return name == ".ruby-version" }

func (rubyVersionFile) Detect(file string, data []byte) ([]Finding, error) {
	value, line := firstLine(data)
	if value == "" {
		return nil, nil
	}
	return []Finding{pinnedFinding("ruby", value, Pinned(strings.TrimPrefix(value, "ruby-")), file, line)}, nil
}
