package detect

import (
	"bytes"
	"encoding/json"
	"strings"
)

// nodeVersionFile reads .nvmrc and .node-version, which pin one Node.js version.
type nodeVersionFile struct{}

func (nodeVersionFile) Match(name string) bool { return name == ".nvmrc" || name == ".node-version" }

func (nodeVersionFile) Detect(file string, data []byte) ([]Finding, error) {
	value, line := firstLine(data)
	if value == "" {
		return nil, nil
	}
	f := Finding{Product: "nodejs", Value: value, Version: Pinned(value), File: file, Line: line}
	if f.Version != "" {
		f.Confidence = Exact
	}
	return []Finding{f}, nil
}

// packageJSON reads engines.node in package.json: the Node.js versions a package supports.
type packageJSON struct{}

func (packageJSON) Match(name string) bool { return name == "package.json" }

func (packageJSON) Detect(file string, data []byte) ([]Finding, error) {
	var pkg struct {
		Engines map[string]string `json:"engines"`
	}
	if err := json.Unmarshal(data, &pkg); err != nil {
		return nil, err
	}
	value, ok := pkg.Engines["node"]
	if !ok {
		return nil, nil
	}
	f := Finding{Product: "nodejs", Value: value, Version: Lowest(value), File: file, Line: keyLine(data, `"engines"`, `"node"`)}
	if f.Version != "" {
		f.Confidence = Range
	}
	return []Finding{f}, nil
}

// firstLine returns the first line with content, trimmed, and its line number; comments starting with # are skipped.
func firstLine(data []byte) (string, int) {
	for i, l := range strings.Split(string(data), "\n") {
		if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "#") {
			return l, i + 1
		}
	}
	return "", 0
}

// keyLine returns the line of the first key after the earlier keys, in order: keyLine(data, `"engines"`, `"node"`)
// finds "node" inside "engines". The value itself is read with a real parser; this only finds where it is.
func keyLine(data []byte, keys ...string) int {
	at := 0
	for _, k := range keys {
		i := bytes.Index(data[at:], []byte(k))
		if i < 0 {
			return 0
		}
		at += i
	}
	return bytes.Count(data[:at], []byte("\n")) + 1
}
