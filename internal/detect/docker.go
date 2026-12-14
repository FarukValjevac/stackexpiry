package detect

import (
	"strings"
)

// dockerfile reads runtime versions from official base images in Dockerfile FROM instructions.
type dockerfile struct{}

var dockerProducts = map[string]string{
	"node": "nodejs", "python": "python", "golang": "go", "ruby": "ruby", "php": "php",
}

func (dockerfile) Match(name string) bool {
	return name == "Dockerfile" || strings.HasPrefix(name, "Dockerfile.") || strings.HasSuffix(name, ".Dockerfile")
}

func (dockerfile) Detect(file string, data []byte) ([]Finding, error) {
	var found []Finding
	var instruction strings.Builder
	var line int
	for i, raw := range strings.Split(string(data), "\n") {
		raw = strings.TrimRight(raw, " \t\r")
		if strings.HasPrefix(strings.TrimSpace(raw), "#") || strings.TrimSpace(raw) == "" {
			continue
		}
		if instruction.Len() == 0 {
			line = i + 1
		}
		if part, ok := strings.CutSuffix(raw, "\\"); ok {
			instruction.WriteString(part)
			continue
		}
		instruction.WriteString(raw)
		words := strings.Fields(instruction.String())
		instruction.Reset()
		if len(words) < 2 || !strings.EqualFold(words[0], "FROM") {
			continue
		}
		args := words[1:]
		for len(args) > 0 && strings.HasPrefix(args[0], "--") {
			args = args[1:]
		}
		if len(args) == 0 {
			continue
		}
		image := args[0]
		name := strings.TrimPrefix(image, "docker.io/library/")
		name, _, _ = strings.Cut(name, "@")
		name, tag, _ := strings.Cut(name, ":")
		product, ok := dockerProducts[name]
		if !ok {
			continue
		}
		version, _, _ := strings.Cut(tag, "-")
		if strings.Contains(tag, "$") {
			version = ""
		}
		found = append(found, pinnedFinding(product, image, Pinned(version), file, line))
	}
	return found, nil
}
