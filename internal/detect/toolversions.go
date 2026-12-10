package detect

import (
	"regexp"
	"slices"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

// toolVersions reads .tool-versions, the file asdf and mise read: one "<tool> <version> [fallbacks...]" per line.
// The first version is the one in use. Tools stackexpiry has no product for are skipped.
type toolVersions struct{}

// toolProducts maps asdf and mise tool names to endoflife.date products.
var toolProducts = map[string]string{
	"nodejs": "nodejs", "node": "nodejs",
	"python": "python",
	"golang": "go", "go": "go",
	"ruby":      "ruby",
	"terraform": "terraform",
	"php":       "php",
	"rust":      "rust",
	"dotnet":    "dotnet", "dotnet-core": "dotnet",
}

func (toolVersions) Match(name string) bool { return name == ".tool-versions" }

func (toolVersions) Detect(file string, data []byte) ([]Finding, error) {
	var found []Finding
	for i, line := range strings.Split(string(data), "\n") {
		line, _, _ = strings.Cut(line, "#") // comments, also at the end of a line
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		product, ok := toolProducts[fields[0]]
		if !ok {
			continue
		}
		// "system", "latest", "ref:..." and "path:..." name no version: the finding stays, without one.
		found = append(found, pinnedFinding(product, fields[1], Pinned(fields[1]), file, i+1))
	}
	return found, nil
}

// miseTOML reads the [tools] table of mise.toml and .mise.toml. A tool's value is a version, a list of versions (the
// first is in use) or a table with a version key.
type miseTOML struct{}

func (miseTOML) Match(name string) bool { return name == "mise.toml" || name == ".mise.toml" }

func (miseTOML) Detect(file string, data []byte) ([]Finding, error) {
	var m struct {
		Tools map[string]any `toml:"tools"`
	}
	if err := toml.Unmarshal(data, &m); err != nil {
		return nil, err
	}
	var found []Finding
	for tool, v := range m.Tools {
		product, ok := toolProducts[tool]
		if !ok {
			continue
		}
		if list, ok := v.([]any); ok && len(list) > 0 {
			v = list[0]
		}
		if table, ok := v.(map[string]any); ok {
			v = table["version"]
		}
		value, _ := v.(string)
		found = append(found, pinnedFinding(product, value, Pinned(value), file, toolLine(data, tool)))
	}
	slices.SortFunc(found, func(a, b Finding) int { return a.Line - b.Line })
	return found, nil
}

// toolLine returns the line of a key in the [tools] table, or 0.
func toolLine(data []byte, tool string) int {
	key := regexp.MustCompile(`^\s*["']?` + regexp.QuoteMeta(tool) + `["']?\s*=`)
	in := false
	for i, l := range strings.Split(string(data), "\n") {
		if t := strings.TrimSpace(l); strings.HasPrefix(t, "[") {
			in = t == "[tools]"
		} else if in && key.MatchString(l) {
			return i + 1
		}
	}
	return 0
}
