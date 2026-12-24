package detect

import (
	"bytes"
	"path"
	"regexp"
	"strings"
)

// models finds AI model IDs in source and configuration files: a quoted string that is exactly a model ID, or in
// configuration files an unquoted value after ":" or "=". IDs inside longer strings are left out, so prose and
// comments rarely match.
type models struct{}

// modelVendors maps a model ID pattern to its product, the deadline file in registry/ai/. Every model ID has a digit,
// which keeps tool and package names such as claude-code or gemini-cli out. When a pattern has an id group, that group
// is the version: a Bedrock ID without its cross-Region prefix, such as us. or global.
var modelVendors = []struct {
	product string
	id      *regexp.Regexp
}{
	{"bedrock-models", regexp.MustCompile(`^(?:(?:us|eu|apac|global|us-gov|jp|au|ca)\.)?(?P<id>(?:anthropic\.claude|google\.(?:gemma|gemini)|openai\.(?:gpt|o[0-9]))-[0-9a-z.:-]*[0-9][0-9a-z.:-]*)$`)},
	{"anthropic-models", regexp.MustCompile(`^claude-[0-9a-z.-]*[0-9][0-9a-z.-]*$`)},
	{"gemini-models", regexp.MustCompile(`^((gemini|imagen|veo)-[0-9a-z.-]*[0-9][0-9a-z.-]*|text-embedding-004|embedding-001|embedding-gecko-001)$`)},
	{"openai-models", regexp.MustCompile(`^(gpt-[0-9][0-9a-z.-]*|gpt-(image|realtime|audio|live)[0-9a-z.-]*|o[1-9](-[0-9a-z-]+)?|chatgpt-4o-latest|codex-mini-latest|dall-e-[23]|tts-1(-hd)?|whisper-1|text-moderation-[0-9a-z]+|(babbage|davinci)-002|computer-use-preview[0-9-]*|sora-2[0-9a-z-]*|ft-o4-mini-[0-9-]+)$`)},
}

// quoted is a string in double, single or back quotes that could be a model ID.
var quoted = regexp.MustCompile("[\"'`]([0-9A-Za-z][0-9A-Za-z._:@-]*)[\"'`]")

// assigned is an unquoted configuration value, such as model: gpt-4o or MODEL=claude-opus-5-5.
var assigned = regexp.MustCompile(`^\s*[A-Za-z0-9_.-]+\s*[:=]\s*([0-9A-Za-z][0-9A-Za-z._:@-]*)\s*(#.*)?$`)

// codeExt are source files read for quoted IDs.
var codeExt = map[string]bool{
	".py": true, ".js": true, ".mjs": true, ".cjs": true, ".ts": true, ".tsx": true, ".jsx": true, ".go": true,
	".java": true, ".kt": true, ".rb": true, ".php": true, ".cs": true, ".rs": true, ".swift": true, ".json": true,
	".tf": true, ".ipynb": true,
}

// configExt are configuration files, read for quoted IDs and unquoted values.
var configExt = map[string]bool{".yaml": true, ".yml": true, ".toml": true, ".ini": true, ".cfg": true, ".env": true}

// config reports whether a file is configuration: by extension, or an env file such as .env.example.
func config(name string) bool {
	return configExt[path.Ext(name)] || strings.HasPrefix(name, ".env")
}

func (models) Match(name string) bool {
	return codeExt[path.Ext(name)] || config(name)
}

func (models) Detect(file string, data []byte) ([]Finding, error) {
	if len(data) > 1<<20 || bytes.IndexByte(data, 0) >= 0 {
		return nil, nil // generated, minified or binary: not where a project names its model
	}
	cfg := config(path.Base(file))
	vertex, azure := vertexSDK.Match(data), azureSDK.Match(data)
	var found []Finding
	for i, line := range strings.Split(string(data), "\n") {
		var values []string
		for _, m := range quoted.FindAllStringSubmatch(line, -1) {
			values = append(values, m[1])
		}
		if m := assigned.FindStringSubmatch(line); cfg && m != nil {
			values = append(values, m[1])
		}
		for _, v := range values {
			if f, ok := model(v, vertex, azure); ok {
				f.File, f.Line = file, i+1
				found = append(found, f)
			}
		}
	}
	return found, nil
}

// vertexSDK finds a Vertex AI client in a file: Claude and Gemini IDs in it use Google Cloud's dates.
var vertexSDK = regexp.MustCompile(`vertexai|aiplatform|AnthropicVertex|vertex_ai|google-vertex`)

// azureSDK finds an Azure OpenAI client, endpoint or deployment in a file: OpenAI IDs in it use Microsoft's dates.
var azureSDK = regexp.MustCompile(`(?i)azure(chat|\.ai\.|[/_-])?openai|openai\.azure\.com|azopenai|@ai-sdk/azure|azurerm_cognitive_deployment|Microsoft\.CognitiveServices/accounts/deployments|openai-go(/v[0-9]+)?/azure|(services\.ai|cognitiveservices)\.azure\.com/openai|api_type\s*=\s*["']?azure`)

// openaiOnly matches names that Azure does not use, such as gpt-3.5-turbo, which is gpt-35-turbo there.
var openaiOnly = regexp.MustCompile(`^gpt-3\.5|-latest$|^(tts|whisper)-1|^text-moderation-`)

// vertexDate is the @version suffix of a Claude model ID on Vertex AI, such as @20240307.
var vertexDate = regexp.MustCompile(`^[0-9]{8}$`)

// model returns the finding for a value that is a model ID. A Claude ID with an @version suffix, or a Claude or
// Gemini ID in a file that uses a Vertex AI client, belongs to Vertex AI; its version is the ID without the suffix.
// An OpenAI ID in a file that uses Azure OpenAI belongs to Azure, unless only OpenAI uses the name.
func model(v string, vertex, azure bool) (Finding, bool) {
	id, suffix, at := strings.Cut(v, "@")
	if at && !vertexDate.MatchString(suffix) {
		return Finding{}, false
	}
	for _, mv := range modelVendors {
		m := mv.id.FindStringSubmatch(id)
		if m == nil {
			continue
		}
		version := id
		if g := mv.id.SubexpIndex("id"); g > 0 {
			version = m[g]
		}
		product := mv.product
		switch {
		case (at && product == "anthropic-models") || (vertex && (product == "anthropic-models" || product == "gemini-models")):
			product = "vertex-models"
		case at:
			return Finding{}, false
		case azure && product == "openai-models" && !openaiOnly.MatchString(id):
			product = "azure-openai-models"
		}
		return pinnedFinding(product, v, version, "", 0), true
	}
	return Finding{}, false
}
