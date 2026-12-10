package detect

import "encoding/json"

// globalJSON reads sdk.version in global.json, the .NET SDK a project builds with.
type globalJSON struct{}

func (globalJSON) Match(name string) bool { return name == "global.json" }

func (globalJSON) Detect(file string, data []byte) ([]Finding, error) {
	var g struct {
		SDK struct {
			Version string `json:"version"`
		} `json:"sdk"`
	}
	if err := json.Unmarshal(data, &g); err != nil {
		return nil, err
	}
	if g.SDK.Version == "" {
		return nil, nil
	}
	return []Finding{pinnedFinding("dotnet", g.SDK.Version, Pinned(g.SDK.Version), file, keyLine(data, `"sdk"`, `"version"`))}, nil
}
