package detect

import (
	"strings"

	"golang.org/x/mod/modfile"
)

// goMod reads the go and toolchain lines of go.mod. The toolchain line pins the Go release that builds the module;
// the go line is the oldest release the module accepts.
type goMod struct{}

func (goMod) Match(name string) bool { return name == "go.mod" }

// goFindings reports the go and toolchain lines of a go.mod or go.work file.
// modfile.File and modfile.WorkFile carry the same *modfile.Go and
// *modfile.Toolchain, so one helper serves both readers.
func goFindings(goLine *modfile.Go, toolchain *modfile.Toolchain, file string) []Finding {
	var found []Finding
	if goLine != nil {
		found = append(found, Finding{
			Product: "go", Value: "go " + goLine.Version, Version: goLine.Version, Confidence: Range,
			File: file, Line: goLine.Syntax.Start.Line,
		})
	}
	if toolchain != nil {
		found = append(found, Finding{
			Product: "go", Value: "toolchain " + toolchain.Name, Version: strings.TrimPrefix(toolchain.Name, "go"),
			Confidence: Exact, File: file, Line: toolchain.Syntax.Start.Line,
		})
	}
	return found
}

func (goMod) Detect(file string, data []byte) ([]Finding, error) {
	f, err := modfile.Parse(file, data, nil)
	if err != nil {
		return nil, err
	}
	return goFindings(f.Go, f.Toolchain, file), nil
}

// goWork reads the go and toolchain lines of go.work. The toolchain line pins the Go release that builds the
// workspace; the go line is the oldest release the workspace accepts.
type goWork struct{}

func (goWork) Match(name string) bool { return name == "go.work" }

func (goWork) Detect(file string, data []byte) ([]Finding, error) {
	f, err := modfile.ParseWork(file, data, nil)
	if err != nil {
		return nil, err
	}
	return goFindings(f.Go, f.Toolchain, file), nil
}

// goVersionFile reads .go-version, the Go version file used by goenv.
type goVersionFile struct{}

func (goVersionFile) Match(name string) bool { return name == ".go-version" }

func (goVersionFile) Detect(file string, data []byte) ([]Finding, error) {
	value, line := firstLine(data)
	if value == "" {
		return nil, nil
	}
	return []Finding{pinnedFinding("go", value, Pinned(strings.TrimPrefix(value, "go")), file, line)}, nil
}
