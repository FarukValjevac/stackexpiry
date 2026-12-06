// Package registry loads stackexpiry's own deadline files: registry/<area>/<product>.yaml, one product per file,
// for deadlines endoflife.date does not cover.
package registry

import (
	"fmt"
	"io/fs"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
)

// Statuses are the allowed values of Entry.Status.
var Statuses = []string{"announced", "deprecation", "retirement", "distrust"}

// File is one deadline file.
type File struct {
	Path    string   `yaml:"-"` // relative to the registry folder, such as ci/github-runners.yaml
	Area    string   `yaml:"-"` // the folder, such as ci
	Product string   `yaml:"product"`
	Title   string   `yaml:"title"`
	Match   []string `yaml:"match"`
	Entries []Entry  `yaml:"entries"`
}

// Entry is one dated deadline of a product version.
type Entry struct {
	Version      string `yaml:"version"`
	Date         Date   `yaml:"date"`
	Status       string `yaml:"status"`
	Source       string `yaml:"source"`
	Fix          string `yaml:"fix"`
	LastVerified Date   `yaml:"last_verified"`
}

// Date is a calendar date written as YYYY-MM-DD, with or without quotes.
type Date struct{ time.Time }

// UnmarshalYAML reads YYYY-MM-DD, quoted or not.
func (d *Date) UnmarshalYAML(n *yaml.Node) error {
	t, err := time.Parse(time.DateOnly, n.Value)
	if err != nil {
		return fmt.Errorf("line %d: %q is not a date: write it as YYYY-MM-DD", n.Line, n.Value)
	}
	d.Time = t
	return nil
}

// Problem is one reason a file is invalid.
type Problem struct {
	File   string // relative to the registry folder
	Field  string // such as entries[0].source; empty for the file as a whole
	Reason string
}

func (p Problem) String() string {
	if p.Field == "" {
		return p.File + ": " + p.Reason
	}
	return p.File + ": " + p.Field + ": " + p.Reason
}

var productName = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// Now is the current time; tests replace it.
var Now = time.Now

// Load reads every deadline file in fsys. It returns the valid files and every problem it finds, not only the first.
func Load(fsys fs.FS) ([]File, []Problem) {
	var files []File
	var problems []Problem
	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		ext := path.Ext(p)
		if d.IsDir() || (ext != ".yaml" && ext != ".yml") {
			return nil
		}
		if ext == ".yml" || strings.Count(p, "/") != 1 {
			problems = append(problems, Problem{p, "", "deadline files go in <area>/<product>.yaml"})
			return nil
		}
		f, fileProblems := load(fsys, p)
		if len(fileProblems) == 0 {
			files = append(files, f)
		}
		problems = append(problems, fileProblems...)
		return nil
	})
	if err != nil {
		problems = append(problems, Problem{".", "", err.Error()})
	}
	return files, problems
}

func load(fsys fs.FS, p string) (File, []Problem) {
	f := File{Path: p, Area: path.Dir(p)}
	r, err := fsys.Open(p)
	if err != nil {
		return f, []Problem{{p, "", err.Error()}}
	}
	defer func() { _ = r.Close() }() // read only: a close error loses nothing
	dec := yaml.NewDecoder(r)
	dec.KnownFields(true) // a misspelled field is an error, not a silently missing value
	if err := dec.Decode(&f); err != nil {
		return f, []Problem{{p, "", "not valid YAML for a deadline file: " + strings.TrimPrefix(err.Error(), "yaml: ")}}
	}
	return f, validate(f)
}

func validate(f File) []Problem {
	var ps []Problem
	add := func(field, reason string, args ...any) {
		ps = append(ps, Problem{f.Path, field, fmt.Sprintf(reason, args...)})
	}
	want := strings.TrimSuffix(path.Base(f.Path), ".yaml")
	switch {
	case f.Product == "":
		add("product", "required")
	case !productName.MatchString(f.Product):
		add("product", "use lowercase letters, digits and single hyphens, such as github-runners")
	case f.Product != want:
		add("product", "must match the file name %q", want)
	}
	if strings.TrimSpace(f.Title) == "" {
		add("title", "required")
	}
	if len(f.Match) == 0 {
		add("match", "list at least one value a detector can find")
	}
	for i, m := range f.Match {
		if strings.TrimSpace(m) == "" {
			add(fmt.Sprintf("match[%d]", i), "must not be empty")
		}
	}
	if len(f.Entries) == 0 {
		add("entries", "list at least one deadline")
	}
	seen := map[string]int{}
	today := Now()
	for i, e := range f.Entries {
		field := func(name string) string { return fmt.Sprintf("entries[%d].%s", i, name) }
		if strings.TrimSpace(e.Version) == "" {
			add(field("version"), "required")
		} else if j, dup := seen[e.Version]; dup {
			add(field("version"), "%q is already in entries[%d]", e.Version, j)
		} else {
			seen[e.Version] = i
		}
		if e.Date.IsZero() {
			add(field("date"), "required, as YYYY-MM-DD")
		}
		if !slices.Contains(Statuses, e.Status) {
			add(field("status"), "must be one of %s", strings.Join(Statuses, ", "))
		}
		if u, err := url.Parse(e.Source); e.Source == "" || err != nil || u.Scheme != "https" || u.Host == "" {
			add(field("source"), "must be an https link to the primary source, such as the vendor's deprecation page")
		}
		if strings.TrimSpace(e.Fix) == "" {
			add(field("fix"), "required: say what to do, in one or two sentences")
		}
		switch {
		case e.LastVerified.IsZero():
			add(field("last_verified"), "required, as YYYY-MM-DD: the day you checked the source")
		case e.LastVerified.After(today):
			add(field("last_verified"), "is in the future")
		}
	}
	return ps
}
