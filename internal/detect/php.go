package detect

import (
	"encoding/json"
	"strings"
)

// composerJSON reads require.php in composer.json, the PHP versions a project supports.
type composerJSON struct{}

func (composerJSON) Match(name string) bool { return name == "composer.json" }

func (composerJSON) Detect(file string, data []byte) ([]Finding, error) {
	var c struct {
		Require map[string]string `json:"require"`
	}
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, err
	}
	value, ok := c.Require["php"]
	if !ok {
		return nil, nil
	}
	// Composer also writes "or" as a single |, which Lowest reads as ||.
	or := strings.ReplaceAll(strings.ReplaceAll(value, "||", "|"), "|", "||")
	f := Finding{Product: "php", Value: value, Version: Lowest(or), File: file, Line: keyLine(data, `"require"`, `"php"`)}
	if f.Version != "" {
		f.Confidence = Range
	}
	return []Finding{f}, nil
}
