package detect

import "strings"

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
