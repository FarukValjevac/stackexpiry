package report

import (
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"time"
)

// SARIF 2.1.0, the subset GitHub code scanning reads.
type sarifLog struct {
	Schema  string     `json:"$schema"`
	Version string     `json:"version"`
	Runs    []sarifRun `json:"runs"`
}

type sarifRun struct {
	Tool    sarifTool     `json:"tool"`
	Results []sarifResult `json:"results"`
}

type sarifTool struct {
	Driver sarifDriver `json:"driver"`
}

type sarifDriver struct {
	Name           string      `json:"name"`
	Version        string      `json:"version"`
	InformationURI string      `json:"informationUri"`
	Rules          []sarifRule `json:"rules"`
}

type sarifRule struct {
	ID               string    `json:"id"`
	ShortDescription sarifText `json:"shortDescription"`
	HelpURI          string    `json:"helpUri,omitempty"`
}

type sarifText struct {
	Text string `json:"text"`
}

type sarifResult struct {
	RuleID    string          `json:"ruleId"`
	Level     string          `json:"level"`
	Message   sarifText       `json:"message"`
	Locations []sarifLocation `json:"locations"`
}

type sarifLocation struct {
	PhysicalLocation sarifPhysical `json:"physicalLocation"`
}

type sarifPhysical struct {
	ArtifactLocation sarifArtifact `json:"artifactLocation"`
	Region           *sarifRegion  `json:"region,omitempty"`
}

type sarifArtifact struct {
	URI string `json:"uri"`
}

type sarifRegion struct {
	StartLine int `json:"startLine"`
}

// SARIF writes one alert per version that has ended (error) or ends within the window (warning), with one rule
// per product. File paths are relative to the scanned folder, prefixed with the system name when that is a relative
// path other than ".", so they stay relative to the repository root GitHub expects.
func SARIF(w io.Writer, systems []System, until, now time.Time, version string) error {
	run := sarifRun{
		Tool: sarifTool{Driver: sarifDriver{
			Name: "stackexpiry", Version: version, InformationURI: "https://github.com/FarukValjevac/stackexpiry",
			Rules: []sarifRule{},
		}},
		Results: []sarifResult{},
	}
	rules := map[string]bool{}
	for _, s := range systems {
		for _, r := range s.Results {
			state := State(r, until, now)
			if state != StateEnded && state != StateDue {
				continue
			}
			id := "end-of-life/" + r.Product
			if !rules[id] {
				rules[id] = true
				run.Tool.Driver.Rules = append(run.Tool.Driver.Rules, sarifRule{
					ID: id, ShortDescription: sarifText{r.Label + " version at or near end of life"}, HelpURI: r.Source,
				})
			}
			level, verb := "warning", "reaches"
			if state == StateEnded {
				level, verb = "error", "reached"
			}
			loc := sarifPhysical{ArtifactLocation: sarifArtifact{URI: r.File}}
			if s.Name != "" && s.Name != "." && !filepath.IsAbs(s.Name) {
				loc.ArtifactLocation.URI = Where(s.Name, r.File)
			}
			if r.Line > 0 {
				loc.Region = &sarifRegion{StartLine: r.Line}
			}
			msg := fmt.Sprintf("%s %s %s end of life on %s (%s). Source: %s", r.Label, r.Cycle, verb, r.EOL, r.Value, r.Source)
			if r.Fix != "" {
				msg += " Fix: " + r.Fix
			}
			run.Results = append(run.Results, sarifResult{
				RuleID: id, Level: level, Message: sarifText{msg}, Locations: []sarifLocation{{PhysicalLocation: loc}},
			})
		}
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(sarifLog{
		Schema: "https://json.schemastore.org/sarif-2.1.0.json", Version: "2.1.0", Runs: []sarifRun{run},
	})
}
