package detect

import (
	"strings"

	"golang.org/x/mod/modfile"
)

// goMod reads the go and toolchain lines of go.mod. The toolchain line pins the Go release that builds the module;
// the go line is the oldest release the module accepts.
type goMod struct{}

func (goMod) Match(name string) bool { return name == "go.mod" }

func (goMod) Detect(file string, data []byte) ([]Finding, error) {
	f, err := modfile.Parse(file, data, nil)
	if err != nil {
		return nil, err
	}
	var found []Finding
	if f.Go != nil {
		found = append(found, Finding{
			Product: "go", Value: "go " + f.Go.Version, Version: f.Go.Version, Confidence: Range,
			File: file, Line: f.Go.Syntax.Start.Line,
		})
	}
	if f.Toolchain != nil {
		found = append(found, Finding{
			Product: "go", Value: "toolchain " + f.Toolchain.Name, Version: strings.TrimPrefix(f.Toolchain.Name, "go"),
			Confidence: Exact, File: file, Line: f.Toolchain.Syntax.Start.Line,
		})
	}
	return found, nil
}

// goWork reads the go line of go.work, the oldest Go release the workspace accepts.
type goWork struct{}

func (goWork) Match(name string) bool { return name == "go.work" }

func (goWork) Detect(file string, data []byte) ([]Finding, error) {
	f, err := modfile.ParseWork(file, data, nil)
	if err != nil {
		return nil, err
	}
	if f.Go == nil {
		return nil, nil
	}
	return []Finding{{
		Product: "go", Value: "go " + f.Go.Version, Version: f.Go.Version, Confidence: Range,
		File: file, Line: f.Go.Syntax.Start.Line,
	}}, nil
}

// goVersionFile reads .go-version, the Go version file used by goenv.
type goVersionFile struct{}

func (goVersionFile) Match(name string) bool { return name == ".go-version" }

func (goVersionFile) Detect(file string, data []byte) ([]Finding, error) {
	value, line := firstLine(data)
	if value == "" {
		return nil, nil
	}
	return []Finding{pinnedFinding("go", value, Pinned(value), file, line)}, nil
}
