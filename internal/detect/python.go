package detect

import (
	"strings"

	"github.com/pelletier/go-toml/v2"
)

// pythonVersionFile reads .python-version (pyenv), one version per line; the first line is the main one.
type pythonVersionFile struct{}

func (pythonVersionFile) Match(name string) bool { return name == ".python-version" }

func (pythonVersionFile) Detect(file string, data []byte) ([]Finding, error) {
	var found []Finding
	for i, line := range strings.Split(string(data), "\n") {
		value := strings.TrimSpace(line)
		if value == "" || strings.HasPrefix(value, "#") {
			continue
		}
		version, _, _ := strings.Cut(value, "/envs/")
		found = append(found, pinnedFinding("python", value, Pinned(version), file, i+1))
	}
	return found, nil
}

// runtimeTxt reads runtime.txt as Heroku and similar platforms use it: python-3.11.4.
type runtimeTxt struct{}

func (runtimeTxt) Match(name string) bool { return name == "runtime.txt" }

func (runtimeTxt) Detect(file string, data []byte) ([]Finding, error) {
	value, line := firstLine(data)
	version, ok := strings.CutPrefix(value, "python-")
	if !ok {
		return nil, nil // another runtime's file
	}
	return []Finding{pinnedFinding("python", value, Pinned(version), file, line)}, nil
}

// pyproject reads the supported Python versions from pyproject.toml: project.requires-python (PEP 621), or
// tool.poetry.dependencies.python for Poetry projects.
type pyproject struct{}

func (pyproject) Match(name string) bool { return name == "pyproject.toml" }

func (pyproject) Detect(file string, data []byte) ([]Finding, error) {
	var p struct {
		Project struct {
			RequiresPython string `toml:"requires-python"`
		} `toml:"project"`
		Tool struct {
			Poetry struct {
				Dependencies map[string]any `toml:"dependencies"`
			} `toml:"poetry"`
		} `toml:"tool"`
	}
	if err := toml.Unmarshal(data, &p); err != nil {
		return nil, err
	}
	value, line := p.Project.RequiresPython, keyLine(data, "[project]", "requires-python")
	if poetry, ok := p.Tool.Poetry.Dependencies["python"].(string); ok && value == "" {
		value, line = poetry, keyLine(data, "[tool.poetry.dependencies]", "python")
	}
	if value == "" {
		return nil, nil
	}
	f := Finding{Product: "python", Value: value, Version: Lowest(value), File: file, Line: line}
	if f.Version != "" {
		f.Confidence = Range
	}
	return []Finding{f}, nil
}

// pipfile reads the Python version of a Pipenv project from Pipfile: requires.python_full_version if set, else
// requires.python_version.
type pipfile struct{}

func (pipfile) Match(name string) bool { return name == "Pipfile" }

func (pipfile) Detect(file string, data []byte) ([]Finding, error) {
	var p struct {
		Requires struct {
			Full  string `toml:"python_full_version"`
			Short string `toml:"python_version"`
		} `toml:"requires"`
	}
	if err := toml.Unmarshal(data, &p); err != nil {
		return nil, err
	}
	value, key := p.Requires.Full, "python_full_version"
	if value == "" {
		value, key = p.Requires.Short, "python_version"
	}
	if value == "" {
		return nil, nil
	}
	return []Finding{pinnedFinding("python", value, Pinned(value), file, keyLine(data, "[requires]", key))}, nil
}

// pinnedFinding is a finding for a value that pins one version; without a version it stays unknown.
func pinnedFinding(product, value, version, file string, line int) Finding {
	f := Finding{Product: product, Value: value, Version: version, File: file, Line: line}
	if version != "" {
		f.Confidence = Exact
	}
	return f
}
