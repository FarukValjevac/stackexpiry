// Package deadlines holds the crypto deadlines stackexpiry imports from pq-readiness: published dates after which
// cryptography that is acceptable today stops being acceptable. pq-readiness maintains the file; stackexpiry reads
// it and never edits it.
package deadlines

//go:generate go run ./gen

import (
	"cmp"
	_ "embed" // crypto.yaml
	"fmt"
	"slices"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
)

// SchemaVersion is the only schema_version of deadlines.yaml this version of stackexpiry reads. New optional fields
// do not change it, so unknown fields are ignored.
const SchemaVersion = 1

// Deadline is one entry of deadlines.yaml.
type Deadline struct {
	ID           string         `yaml:"id"`
	Title        string         `yaml:"title"`
	Date         time.Time      `yaml:"date"`
	Status       string         `yaml:"status"` // how certain the date is: final, announced or draft
	Kind         string         `yaml:"kind"`   // what happens on the date: distrust, deprecation or disallowed
	AppliesTo    map[string]any `yaml:"applies_to"`
	Fix          string         `yaml:"fix"`
	Source       string         `yaml:"source"`
	LastVerified time.Time      `yaml:"last_verified"`
}

type file struct {
	SchemaVersion int        `yaml:"schema_version"`
	Deadlines     []Deadline `yaml:"deadlines"`
}

//go:embed crypto.yaml
var builtin []byte

// Builtin returns the crypto deadlines built into stackexpiry, soonest first.
func Builtin() ([]Deadline, error) { return Parse(builtin) }

// Parse reads a deadlines.yaml, checks what stackexpiry relies on and returns the deadlines soonest first.
func Parse(data []byte) ([]Deadline, error) {
	var f file
	if err := yaml.Unmarshal(data, &f); err != nil {
		return nil, err
	}
	if f.SchemaVersion != SchemaVersion {
		return nil, fmt.Errorf("schema_version %d: this stackexpiry reads only %d", f.SchemaVersion, SchemaVersion)
	}
	for i, d := range f.Deadlines {
		var missing []string
		for name, empty := range map[string]bool{
			"id": d.ID == "", "title": d.Title == "", "date": d.Date.IsZero(), "status": d.Status == "",
			"kind": d.Kind == "", "fix": d.Fix == "", "source": !strings.HasPrefix(d.Source, "https://"),
		} {
			if empty {
				missing = append(missing, name)
			}
		}
		if len(missing) > 0 {
			slices.Sort(missing)
			return nil, fmt.Errorf("deadlines[%d] %s: missing or invalid %s", i, d.ID, strings.Join(missing, ", "))
		}
	}
	slices.SortStableFunc(f.Deadlines, func(a, b Deadline) int { return a.Date.Compare(b.Date) })
	return f.Deadlines, nil
}

// Affects describes applies_to in one line, such as "certificates: ca, ECDSA, P-256; algorithms: RSA, ECDSA".
func (d Deadline) Affects() string {
	keys := make([]string, 0, len(d.AppliesTo))
	for k := range d.AppliesTo {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+": "+strings.Join(values(d.AppliesTo[k]), ", "))
	}
	return strings.Join(parts, "; ")
}

// values flattens a YAML value into its scalar values, maps in key order.
func values(v any) []string {
	switch v := v.(type) {
	case []any:
		var out []string
		for _, x := range v {
			out = append(out, values(x)...)
		}
		return out
	case map[string]any:
		keys := make([]string, 0, len(v))
		for k := range v {
			keys = append(keys, k)
		}
		// Read like a phrase: role (CA), then key types, then details; other fields after, in name order.
		order := []string{"role", "key_types", "key_details"}
		rank := func(k string) int {
			if i := slices.Index(order, k); i >= 0 {
				return i
			}
			return len(order)
		}
		slices.SortFunc(keys, func(a, b string) int { return cmp.Or(cmp.Compare(rank(a), rank(b)), strings.Compare(a, b)) })
		var out []string
		for _, k := range keys {
			switch {
			case k == "role" && v[k] == "any":
				continue
			case k == "role" && v[k] == "ca":
				out = append(out, "CA")
			default:
				out = append(out, values(v[k])...)
			}
		}
		return out
	case nil:
		return nil
	}
	return []string{fmt.Sprint(v)}
}

// Imported names the pq-readiness release the built-in copy comes from, or is empty before the first import.
func Imported() string {
	for _, line := range strings.Split(string(builtin), "\n") {
		if s, ok := strings.CutPrefix(line, "# source: "); ok && s != "none yet" {
			return s
		}
	}
	return ""
}
