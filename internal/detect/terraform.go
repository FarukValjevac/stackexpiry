package detect

import (
	"regexp"
	"strings"
)

// terraformVersionFile reads .terraform-version, the Terraform version file used by tfenv.
type terraformVersionFile struct{}

func (terraformVersionFile) Match(name string) bool { return name == ".terraform-version" }

func (terraformVersionFile) Detect(file string, data []byte) ([]Finding, error) {
	value, line := firstLine(data)
	if value == "" {
		return nil, nil
	}
	return []Finding{pinnedFinding("terraform", value, Pinned(value), file, line)}, nil
}

// terraformBlock reads required_version in the terraform block of .tf files: the Terraform versions a configuration
// accepts, such as ">= 1.5" or "~> 1.5".
type terraformBlock struct{}

// requiredVersion matches the terraform block's opening line and its required_version line.
var (
	terraformOpen   = regexp.MustCompile(`^\s*terraform\s*\{`)
	requiredVersion = regexp.MustCompile(`^\s*required_version\s*=\s*"([^"]*)"`)
)

func (terraformBlock) Match(name string) bool { return strings.HasSuffix(name, ".tf") }

func (terraformBlock) Detect(file string, data []byte) ([]Finding, error) {
	var found []Finding
	depth := 0 // brace depth inside a terraform block; 0 is outside
	for i, l := range strings.Split(string(data), "\n") {
		if depth == 0 {
			if terraformOpen.MatchString(l) {
				depth = 1
			}
			continue
		}
		if m := requiredVersion.FindStringSubmatch(l); m != nil && depth == 1 {
			f := Finding{Product: "terraform", Value: m[1], Version: Lowest(m[1]), File: file, Line: i + 1}
			if f.Version != "" {
				f.Confidence = Range
			}
			found = append(found, f)
		}
		depth += strings.Count(l, "{") - strings.Count(l, "}")
	}
	return found, nil
}
