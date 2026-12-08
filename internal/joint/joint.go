// Package joint combines stackexpiry's and pq-readiness's JSON results into one report: what is affected, by
// when, and what to do. It reads only the JSON files; it never scans.
package joint

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/FarukValjevac/stackexpiry/internal/deadlines"
	"github.com/FarukValjevac/stackexpiry/internal/eol"
)

// Input is one JSON file as written by `stackexpiry scan --format json` or by pq-readiness's JSON output.
type Input struct {
	Name          string // the file name, for messages
	Tool          string
	Version       string
	SchemaVersion int
	SE            []seItem
	PQ            []pqItem
}

type header struct {
	SchemaVersion int             `json:"schema_version"`
	Tool          string          `json:"tool"`
	Version       string          `json:"version"`
	Items         json.RawMessage `json:"items"`
}

type location struct {
	File string `json:"file"`
	Line int    `json:"line"`
}

type seItem struct {
	System     string   `json:"system"`
	Repository *string  `json:"repository"`
	Label      string   `json:"label"`
	Cycle      string   `json:"cycle"`
	Value      string   `json:"value"`
	Location   location `json:"location"`
	EndOfLife  eol.Date `json:"end_of_life"`
	State      string   `json:"state"`
	Source     string   `json:"source"`
	Fix        *string  `json:"fix"`
}

type pqItem struct {
	System      string    `json:"system"`
	Repository  *string   `json:"repository"`
	Check       string    `json:"check"`
	Severity    string    `json:"severity"`
	Algorithm   *string   `json:"algorithm"`
	Component   *string   `json:"component"` // the library, runtime or key, such as "jsonwebtoken 9.0.2"
	Location    *location `json:"location"`
	DeadlineIDs []string  `json:"deadline_ids"`
	Fix         *string   `json:"fix"`
	Status      string    `json:"status"`
}

// Parse reads one result file. Unknown fields are ignored; an unknown tool or schema_version is an error.
func Parse(name string, data []byte) (Input, error) {
	var h header
	if err := json.Unmarshal(data, &h); err != nil {
		return Input{}, fmt.Errorf("%s: %w", name, err)
	}
	in := Input{Name: name, Tool: h.Tool, Version: h.Version, SchemaVersion: h.SchemaVersion}
	if h.SchemaVersion != 1 {
		return Input{}, fmt.Errorf("%s: schema_version %d: this stackexpiry reads only 1", name, h.SchemaVersion)
	}
	var err error
	switch h.Tool {
	case "stackexpiry":
		err = json.Unmarshal(h.Items, &in.SE)
	case "pq-readiness":
		err = json.Unmarshal(h.Items, &in.PQ)
	default:
		return Input{}, fmt.Errorf("%s: tool %q: expected stackexpiry or pq-readiness JSON", name, h.Tool)
	}
	if err != nil {
		return Input{}, fmt.Errorf("%s: items: %w", name, err)
	}
	return in, nil
}

// Hit is one place a deadline or finding applies: a system and, where known, a file and line.
type Hit struct {
	System string
	What   string // what was found there, such as "go 1.24.0" or "ECDSA P-256 (certificate-chain)"
	Where  string // file:line, or empty for a domain
}

// Deadline is one dated entry of the timeline with every place it applies.
type Deadline struct {
	Date      eol.Date
	Title     string
	Kind      string // what happens: end of life, distrust, deprecation, disallowed
	Certainty string // for crypto deadlines: final, announced or draft
	Fix       string
	Source    string
	Verified  time.Time // for crypto deadlines: the day the source was last checked
	Hits      []Hit
}

// Now is a finding that needs action and has no published date: it is due now.
type Now struct {
	Hit
	Severity string
	Fix      string
}

// SystemSummary counts per system.
type SystemSummary struct {
	Name                    string
	Ended, Upcoming, Crypto int
}

// Report is everything the Markdown needs, built from the inputs.
type Report struct {
	Inputs    []Input
	Now       []Now
	Timeline  []Deadline
	Unknown   map[string][]Hit // pq-readiness deadline ids missing from stackexpiry's copy of the crypto deadlines
	Systems   []SystemSummary
	Generated time.Time
}

// Build joins the inputs. crypto resolves pq-readiness deadline ids to dates.
func Build(inputs []Input, crypto []deadlines.Deadline, now time.Time) Report {
	r := Report{Inputs: inputs, Unknown: map[string][]Hit{}, Generated: now}
	byKey := map[string]*Deadline{}
	systems := map[string]*SystemSummary{}
	sys := func(name string) *SystemSummary {
		if systems[name] == nil {
			systems[name] = &SystemSummary{Name: name}
		}
		return systems[name]
	}
	add := func(key string, d Deadline, h Hit) {
		if byKey[key] == nil {
			byKey[key] = &d
		}
		byKey[key].Hits = append(byKey[key].Hits, h)
	}
	for _, in := range inputs {
		for _, it := range in.SE {
			if it.State != "ended" && it.State != "due" && it.State != "later" {
				continue
			}
			name := cmp.Or(deref(it.Repository), it.System) // one repository, one name (C4)
			s := sys(name)
			if it.State == "ended" {
				s.Ended++
			} else {
				s.Upcoming++
			}
			title := it.Label + " " + it.Cycle + " end of life"
			add("se:"+title+it.EndOfLife.String(), Deadline{
				Date: it.EndOfLife, Title: title, Kind: "end of life", Source: it.Source,
				Fix: cmp.Or(deref(it.Fix), "Move to a release that is still supported; the source lists them."),
			}, Hit{System: name, What: it.Value, Where: fmt.Sprintf("%s:%d", it.Location.File, it.Location.Line)})
		}
		for _, it := range in.PQ {
			name := cmp.Or(deref(it.Repository), it.System)
			needsAction := it.Status == "needs-action"
			if needsAction {
				sys(name).Crypto++
			}
			what := strings.TrimSpace(deref(it.Component) + " " + deref(it.Algorithm)) // "certificate ECDSA P-256"
			h := Hit{System: name, What: cmp.Or(what, "?") + " (" + it.Check + ")"}
			if it.Location != nil {
				h.Where = it.Location.File
				if it.Location.Line > 0 {
					h.Where += fmt.Sprintf(":%d", it.Location.Line)
				}
			}
			// Everything a deadline applies to goes on the timeline, even when it is fine today; without a
			// deadline, only what needs action is listed, as due now.
			if len(it.DeadlineIDs) == 0 {
				if needsAction {
					r.Now = append(r.Now, Now{Hit: h, Severity: it.Severity, Fix: deref(it.Fix)})
				}
				continue
			}
			for _, id := range it.DeadlineIDs {
				i := slices.IndexFunc(crypto, func(d deadlines.Deadline) bool { return d.ID == id })
				if i < 0 {
					r.Unknown[id] = append(r.Unknown[id], h)
					continue
				}
				d := crypto[i]
				add("pq:"+id, Deadline{
					Date: eol.Date{Time: d.Date}, Title: d.Title, Kind: d.Kind, Certainty: d.Status, Fix: d.Fix, Source: d.Source,
					Verified: d.LastVerified,
				}, h)
			}
		}
	}
	for _, d := range byKey {
		r.Timeline = append(r.Timeline, *d)
	}
	slices.SortFunc(r.Timeline, func(a, b Deadline) int {
		return cmp.Or(a.Date.Compare(b.Date.Time), cmp.Compare(a.Title, b.Title))
	})
	rank := map[string]int{"high": 0, "medium": 1, "low": 2}
	slices.SortStableFunc(r.Now, func(a, b Now) int {
		return cmp.Or(cmp.Compare(rank[a.Severity], rank[b.Severity]), cmp.Compare(a.System, b.System))
	})
	for _, s := range systems {
		r.Systems = append(r.Systems, *s)
	}
	slices.SortFunc(r.Systems, func(a, b SystemSummary) int { return cmp.Compare(a.Name, b.Name) })
	return r
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
