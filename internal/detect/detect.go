// Package detect finds what a project uses, and where, by reading its files: runtime versions, CI runner images
// and AI model IDs. It does not know any dates; matching findings to deadlines is the match package's job.
package detect

import (
	"bytes"
	"fmt"
	"io/fs"
	"path"
)

// Confidence says how precisely a finding names a version.
type Confidence string

// Confidence levels.
const (
	Exact Confidence = "exact" // the file pins a version, such as 20.11.0 in .nvmrc
	Range Confidence = "range" // the file allows a range; Version is its lowest version, such as 18 for >=18
)

// Finding is one version found in one file.
type Finding struct {
	Product    string     `json:"product"`              // endoflife.date product, such as go, nodejs or python
	Value      string     `json:"value"`                // as written in the file
	Version    string     `json:"version"`              // the lowest version the value allows; empty when it names none
	Confidence Confidence `json:"confidence,omitempty"` // empty when Version is empty
	File       string     `json:"file"`                 // relative to the scanned folder, with forward slashes
	Line       int        `json:"line"`
}

// Detector finds versions in one kind of file.
type Detector interface {
	// Match reports whether the detector reads files with this base name.
	Match(name string) bool
	// Detect returns the findings in one file. File and Line are set by the detector.
	Detect(file string, data []byte) ([]Finding, error)
}

// Detectors are all detectors, in the order they run.
var Detectors = []Detector{goMod{}, goWork{}, goVersionFile{}, nodeVersionFile{}, packageJSON{}, pythonVersionFile{}, runtimeTxt{}, pyproject{}, terraformVersionFile{}, terraformBlock{}, toolVersions{}, miseTOML{}, rubyVersionFile{}, gemfile{}, pipfile{}, globalJSON{}, composerJSON{}, rustToolchain{}, workflow{}, dockerfile{}, models{}}

// skipDirs are folders that hold other people's code, generated files or test fixtures, never the project's own
// versions.
var skipDirs = map[string]bool{
	".git": true, ".hg": true, ".svn": true,
	"node_modules": true, "vendor": true, "testdata": true,
	".venv": true, "venv": true, "__pycache__": true, ".tox": true,
}

// Find walks fsys and runs every detector on the files it matches, leaving out what exclude matches. A file a
// detector cannot read is reported as a problem; the walk goes on.
func Find(fsys fs.FS, exclude Exclude) ([]Finding, []error) {
	var findings []Finding
	var problems []error
	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			problems = append(problems, err)
			return nil
		}
		if d.IsDir() {
			if p != "." && (skipDirs[d.Name()] || exclude.Match(p)) {
				return fs.SkipDir
			}
			return nil
		}
		if exclude.Match(p) {
			return nil
		}
		for _, det := range Detectors {
			if !det.Match(path.Base(p)) {
				continue
			}
			data, err := fs.ReadFile(fsys, p)
			if err != nil {
				problems = append(problems, err)
				continue
			}
			found, err := det.Detect(p, bytes.TrimPrefix(data, []byte("\uFEFF"))) // some editors start a file with a BOM
			if err != nil {
				problems = append(problems, fmt.Errorf("%s: %w", p, err))
				continue
			}
			findings = append(findings, found...)
		}
		return nil
	})
	if err != nil {
		problems = append(problems, err)
	}
	return findings, problems
}
