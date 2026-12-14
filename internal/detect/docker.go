package detect

import (
	"regexp"
	"strings"
)

// dockerfile reads runtime versions from official base images in Dockerfile FROM instructions.
type dockerfile struct{}

var dockerProducts = map[string]string{
	"node": "nodejs", "python": "python", "golang": "go", "ruby": "ruby", "php": "php",
}

type dockerHeredoc struct {
	delimiter string
	stripTabs bool
}

var (
	dockerWords       = regexp.MustCompile(`(?:[^\s"'\\]+|\\.|"(?:[^"\\]|\\.)*"|'[^']*')+`)
	dockerHeredocWord = regexp.MustCompile(`^[0-9]*<<(-?)(?:"([^"]+)"|'([^']+)'|([^<>"'\s]+))$`)
)

// Only RUN, COPY, and ADD can start heredocs. Tokenize quoted strings as whole
// words so an argument such as "<<EOF" is not treated as a heredoc operator.
func dockerHeredocs(instruction string) []dockerHeredoc {
	if !strings.Contains(instruction, "<<") {
		return nil
	}
	words := dockerWords.FindAllString(instruction, -1)
	if len(words) > 0 && strings.EqualFold(words[0], "ONBUILD") {
		words = words[1:]
	}
	if len(words) < 2 {
		return nil
	}
	switch strings.ToUpper(words[0]) {
	case "RUN", "COPY", "ADD":
	default:
		return nil
	}
	var docs []dockerHeredoc
	for _, word := range words[1:] {
		match := dockerHeredocWord.FindStringSubmatch(word)
		if match == nil || (match[1] == "" && match[4] == "-") {
			continue
		}
		for _, delimiter := range match[2:] {
			if delimiter != "" {
				docs = append(docs, dockerHeredoc{delimiter: delimiter, stripTabs: match[1] == "-"})
				break
			}
		}
	}
	return docs
}

func (dockerfile) Match(name string) bool {
	return name == "Dockerfile" || strings.HasPrefix(name, "Dockerfile.") || strings.HasSuffix(name, ".Dockerfile")
}

func (dockerfile) Detect(file string, data []byte) ([]Finding, error) {
	var found []Finding
	var instruction strings.Builder
	var docs []dockerHeredoc
	var line int
	for i, raw := range strings.Split(string(data), "\n") {
		if len(docs) > 0 {
			terminator := strings.TrimSuffix(raw, "\r")
			if docs[0].stripTabs {
				terminator = strings.TrimLeft(terminator, "\t")
			}
			if terminator == docs[0].delimiter {
				docs = docs[1:]
			}
			continue
		}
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
		text := instruction.String()
		docs = dockerHeredocs(text)
		words := strings.Fields(text)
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
