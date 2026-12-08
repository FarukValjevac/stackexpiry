package report

import (
	"encoding/json"
	"io"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/FarukValjevac/stackexpiry/internal/eol"
	"github.com/FarukValjevac/stackexpiry/internal/match"
)

// SchemaVersion is the version of the JSON output. It changes only when a field is renamed, removed or changes
// meaning; new fields do not change it, so readers should ignore fields they do not know.
const SchemaVersion = 1

// System is one scanned folder or repository and its results.
type System struct {
	Name       string
	Repository string // normalised origin remote, host/owner/repo; empty when there is none
	Results    []match.Result
}

// States of a result in the JSON output.
const (
	StateEnded     = "ended"     // the end-of-life date has passed
	StateDue       = "due"       // it ends within the lookahead window
	StateLater     = "later"     // it ends after the window
	StateNoDate    = "no-date"   // the release cycle has no end date yet
	StateUnmatched = "unmatched" // no release cycle matched; note says why
)

type document struct {
	SchemaVersion  int      `json:"schema_version"`
	Tool           string   `json:"tool"`
	Version        string   `json:"version"`
	Generated      string   `json:"generated"`
	LookaheadUntil eol.Date `json:"lookahead_until"`
	Items          []item   `json:"items"`
}

type item struct {
	System     string   `json:"system"`
	Repository *string  `json:"repository"`
	Product    string   `json:"product"`
	Label      string   `json:"label"`
	Cycle      string   `json:"cycle"`
	Value      string   `json:"value"`
	Version    string   `json:"version"`
	Confidence string   `json:"confidence"`
	Location   location `json:"location"`
	EndOfLife  eol.Date `json:"end_of_life"`
	State      string   `json:"state"`
	DaysLeft   *int     `json:"days_left"`
	Source     string   `json:"source"`
	Fix        *string  `json:"fix"`
	Note       string   `json:"note"`
}

type location struct {
	File string `json:"file"`
	Line int    `json:"line"`
}

// JSON writes every result of every system, whatever the window; until (zero for no limit) only sets each state.
func JSON(w io.Writer, systems []System, until, now time.Time, version string) error {
	doc := document{
		SchemaVersion:  SchemaVersion,
		Tool:           "stackexpiry",
		Version:        version,
		Generated:      now.UTC().Format(time.RFC3339),
		LookaheadUntil: eol.Date{Time: until},
		Items:          []item{},
	}
	for _, s := range systems {
		for _, r := range s.Results {
			doc.Items = append(doc.Items, item{
				System: s.Name, Repository: orNil(s.Repository), Product: r.Product, Label: r.Label, Cycle: r.Cycle, Value: r.Value,
				Version: r.Version, Confidence: string(r.Confidence), Location: location{r.File, r.Line},
				EndOfLife: r.EOL, State: State(r, until, now), DaysLeft: daysLeft(r.EOL, now),
				Source: r.Source, Fix: orNil(r.Fix), Note: r.Note,
			})
		}
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(doc)
}

// State says where a result stands on the day of now, with until as the end of the window (zero for no limit).
func State(r match.Result, until, now time.Time) string {
	switch {
	case r.Cycle == "":
		return StateUnmatched
	case r.EOL.IsZero():
		return StateNoDate
	case Status(r.EOL, now) == "ended":
		return StateEnded
	case until.IsZero() || !r.EOL.After(until):
		return StateDue
	}
	return StateLater
}

// daysLeft counts the days from today to d, negative once it has passed, or nil for a zero date.
func daysLeft(d eol.Date, now time.Time) *int {
	if d.IsZero() {
		return nil
	}
	n := int(d.Sub(now.Truncate(24*time.Hour)).Hours() / 24)
	return &n
}

// Where names a file inside a system: the system and the file joined with a slash. URLs are joined as they are,
// because cleaning would turn file:///x into file:/x, and lose a trailing .git, so they read like the repository.
func Where(system, file string) string {
	if strings.Contains(system, "://") || strings.HasPrefix(system, "git@") {
		return strings.TrimSuffix(strings.TrimSuffix(system, "/"), ".git") + "/" + file
	}
	return path.Join(filepath.ToSlash(system), file)
}

// orNil returns nil for an empty string, so the field is null in JSON.
func orNil(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
