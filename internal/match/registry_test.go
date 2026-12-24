package match

import (
	"context"
	"testing"
	"time"

	"github.com/FarukValjevac/stackexpiry/internal/detect"
	"github.com/FarukValjevac/stackexpiry/internal/registry"
	deadlinefiles "github.com/FarukValjevac/stackexpiry/registry"
)

// TestWithRegistry uses the deadline files built into stackexpiry, so it also checks that they load.
func TestWithRegistry(t *testing.T) {
	files, problems := registry.Load(deadlinefiles.Files)
	if len(problems) > 0 || len(files) == 0 {
		t.Fatalf("built-in registry: %d files, problems %v", len(files), problems)
	}
	results := Match(context.Background(), WithRegistry(files, &products{}), []detect.Finding{
		{Product: "github-runners", Value: "ubuntu-20.04", Version: "ubuntu-20.04", Confidence: detect.Exact},
		{Product: "github-runners", Value: "ubuntu-24.04", Version: "ubuntu-24.04", Confidence: detect.Exact},
		{Product: "python", Value: "3.13", Version: "3.13", Confidence: detect.Exact},
	}, time.Now())
	want := []struct{ cycle, eol, source string }{
		{"ubuntu-20.04", "2025-04-15", "https://github.com/actions/runner-images/issues/11101"},
		{"ubuntu-24.04", "unknown", ""}, // no retirement announced: no date yet, not an error
		{"3.13", "2029-10-31", "https://endoflife.date/python"},
	}
	for i, w := range want {
		r := results[i]
		if r.Cycle != w.cycle || r.EOL.String() != w.eol || r.Source != w.source || r.Note != "" {
			t.Errorf("result %d = cycle %q, EOL %s, source %q, note %q; want %+v", i, r.Cycle, r.EOL, r.Source, r.Note, w)
		}
	}
	if results[0].Label != "GitHub-hosted runner image" {
		t.Errorf("label = %q", results[0].Label)
	}
}

// TestDeadlineFilesMatchExactly checks that a model never gets the date of another one whose name is its beginning.
func TestDeadlineFilesMatchExactly(t *testing.T) {
	files, _ := registry.Load(deadlinefiles.Files)
	for _, tc := range []struct{ product, version, eol string }{
		{"openai-models", "gpt-5", "2026-12-11"},
		{"openai-models", "gpt-5.2", "unknown"},             // not gpt-5
		{"gemini-models", "veo-2.0-generate-001", "listed"}, // the v is part of the name
		{"github-runners", "ubuntu-22.04-arm", "listed"},
		{"vertex-models", "claude-3-haiku", "listed"},
		{"bedrock-models", "anthropic.claude-3-haiku-20240307-v1:0", "listed"},
	} {
		r := Match(context.Background(), WithRegistry(files, &products{}), []detect.Finding{{Product: tc.product, Version: tc.version}}, time.Now())[0]
		ok := r.EOL.String() == tc.eol || (tc.eol == "listed" && !r.EOL.IsZero())
		if r.Cycle != tc.version || !ok || r.Note != "" {
			t.Errorf("%s %s = cycle %q, EOL %s, note %q; want EOL %s", tc.product, tc.version, r.Cycle, r.EOL, r.Note, tc.eol)
		}
	}
}
