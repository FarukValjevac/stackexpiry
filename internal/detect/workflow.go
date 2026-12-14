package detect

import (
	"path"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"
)

// workflow reads GitHub-hosted runs-on labels and runtime setup steps in .github/workflows/.
type workflow struct{}

// hostedImage is a GitHub-hosted runner label such as ubuntu-22.04, windows-2022 or macos-15-xlarge. The -latest
// labels are left out: they move to a newer image instead of being retired.
var hostedImage = regexp.MustCompile(`^(ubuntu|windows|macos)-[0-9][0-9a-z.-]*$`)

// matrixRef names one matrix key, such as ${{ matrix.os }}.
var matrixRef = regexp.MustCompile(`^\$\{\{\s*matrix\.([A-Za-z0-9_-]+)\s*\}\}$`)

func (workflow) Match(name string) bool {
	return strings.HasSuffix(name, ".yml") || strings.HasSuffix(name, ".yaml")
}

func (workflow) Detect(file string, data []byte) ([]Finding, error) {
	if path.Dir(file) != ".github/workflows" {
		return nil, nil // another YAML file
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	if len(doc.Content) == 0 {
		return nil, nil
	}
	var found []Finding
	for _, job := range values(child(doc.Content[0], "jobs")) {
		for _, label := range labels(job) {
			if hostedImage.MatchString(label.Value) {
				found = append(found, pinnedFinding("github-runners", label.Value, label.Value, file, label.Line))
			}
		}
		steps := child(job, "steps")
		if steps == nil || steps.Kind != yaml.SequenceNode {
			continue
		}
		for _, step := range steps.Content {
			uses := child(step, "uses")
			if uses == nil || uses.Kind != yaml.ScalarNode {
				continue
			}
			action, _, ok := strings.Cut(uses.Value, "@")
			if !ok {
				continue
			}
			var product, input string
			switch action {
			case "actions/setup-node":
				product, input = "nodejs", "node-version"
			case "actions/setup-python":
				product, input = "python", "python-version"
			case "actions/setup-go":
				product, input = "go", "go-version"
			default:
				continue
			}
			for _, version := range matrixValues(job, child(child(step, "with"), input)) {
				if version.Tag != "!!null" && strings.TrimSpace(version.Value) != "" {
					found = append(found, pinnedFinding(product, version.Value, Pinned(version.Value), file, version.Line))
				}
			}
		}
	}
	return found, nil
}

// labels returns the runs-on labels of one job: a single label, a list, {group, labels}, or a matrix key whose
// values the job's strategy lists. Each label keeps the line it is written on.
func labels(job *yaml.Node) []*yaml.Node {
	runsOn := child(job, "runs-on")
	if runsOn == nil {
		return nil
	}
	if runsOn.Kind == yaml.MappingNode {
		runsOn = child(runsOn, "labels")
	}
	return matrixValues(job, runsOn)
}

// matrixValues expands simple matrix lookups from the same job, preserving the value location.
func matrixValues(job, value *yaml.Node) []*yaml.Node {
	var out []*yaml.Node
	for _, n := range scalars(value) {
		if m := matrixRef.FindStringSubmatch(n.Value); m != nil {
			out = append(out, scalars(child(child(child(job, "strategy"), "matrix"), m[1]))...)
			continue
		}
		out = append(out, n)
	}
	return out
}

// child returns the value of key in a mapping, or nil.
func child(n *yaml.Node, key string) *yaml.Node {
	if n == nil || n.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == key {
			return n.Content[i+1]
		}
	}
	return nil
}

// values returns the values of a mapping, in order.
func values(n *yaml.Node) []*yaml.Node {
	if n == nil || n.Kind != yaml.MappingNode {
		return nil
	}
	var out []*yaml.Node
	for i := 1; i < len(n.Content); i += 2 {
		out = append(out, n.Content[i])
	}
	return out
}

// scalars returns a scalar, or the scalars of a sequence.
func scalars(n *yaml.Node) []*yaml.Node {
	switch {
	case n == nil:
		return nil
	case n.Kind == yaml.ScalarNode:
		return []*yaml.Node{n}
	case n.Kind == yaml.SequenceNode:
		var out []*yaml.Node
		for _, c := range n.Content {
			if c.Kind == yaml.ScalarNode {
				out = append(out, c)
			}
		}
		return out
	}
	return nil
}
