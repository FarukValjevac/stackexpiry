package detect

import (
	"regexp"
	"strconv"
	"strings"
)

var (
	// pinned matches a single version as pinned in a version file: 20, v20.11.0, 3.11.4.
	pinned = regexp.MustCompile(`^v?(\d+(?:\.\d+)*)$`)
	// bound matches one comparison in a range: an optional operator, then a version with optional x or * parts.
	bound = regexp.MustCompile(`(>=|<=|~=|===|==|!=|\^|~|>|<|=)?\s*v?(\d+(?:\.(?:\d+|[xX*]))*)`)
)

// Pinned returns the version a version file pins, without a leading v, or "" when the value names none
// (lts/iron, node, system).
func Pinned(value string) string {
	m := pinned.FindStringSubmatch(strings.TrimSpace(value))
	if m == nil {
		return ""
	}
	return m[1]
}

// Lowest returns the lowest version a range allows, for npm ranges (>=18 <23, ^16.14 || 18.x, 18 - 20) and Python
// specifiers (>=3.10,<4, ~=3.11). Upper bounds and exclusions are ignored; "" means the range names no lower bound.
func Lowest(constraint string) string {
	lowest := ""
	for _, alt := range strings.Split(constraint, "||") {
		for _, m := range bound.FindAllStringSubmatch(alt, -1) {
			if op := m[1]; op == "<" || op == "<=" || op == "!=" {
				continue
			}
			v := trimWildcards(m[2])
			if lowest == "" || less(v, lowest) {
				lowest = v
			}
			break // the first lower bound of an alternative is its lowest; the rest narrow it from above
		}
	}
	return lowest
}

// trimWildcards turns 18.x and 3.* into 18 and 3.
func trimWildcards(v string) string {
	parts := strings.Split(v, ".")
	for i, p := range parts {
		if _, err := strconv.Atoi(p); err != nil {
			return strings.Join(parts[:i], ".")
		}
	}
	return v
}

// less compares dotted versions numerically: 3.9 < 3.10, 18 < 18.1.
func less(a, b string) bool {
	as, bs := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(as) && i < len(bs); i++ {
		x, _ := strconv.Atoi(as[i])
		y, _ := strconv.Atoi(bs[i])
		if x != y {
			return x < y
		}
	}
	return len(as) < len(bs)
}
