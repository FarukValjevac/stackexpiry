package report

import (
	"bytes"
	"strings"
	"testing"

	"github.com/FarukValjevac/stackexpiry/internal/detect"
	"github.com/FarukValjevac/stackexpiry/internal/match"
)

func TestStyle(t *testing.T) {
	off, on := Style{}, Style{On: true}
	for _, f := range []func(Style, string) string{Style.Bold, Style.Dim, Style.Red, Style.Yellow, Style.Green} {
		if got := f(off, "ended"); got != "ended" {
			t.Errorf("off: %q, want the text unchanged", got)
		}
		if got := f(on, "ended"); !strings.HasPrefix(got, "\x1b[") || !strings.HasSuffix(got, "ended\x1b[0m") {
			t.Errorf("on: %q, want the text wrapped in ANSI codes", got)
		}
		if got := f(on, ""); got != "" {
			t.Errorf("on, empty: %q, want empty", got)
		}
	}
}

func TestStyledText(t *testing.T) {
	results := []match.Result{{
		Finding: detect.Finding{Product: "go", Value: "go 1.24.0", Version: "1.24.0", Confidence: detect.Range, File: "go.mod", Line: 3},
		Label:   "Go", Cycle: "1.24", EOL: date("2026-02-10"), Source: "https://endoflife.date/go",
	}}
	var plain, styled bytes.Buffer
	if err := Text(&plain, results, now); err != nil {
		t.Fatal(err)
	}
	if err := (Style{On: true}).Text(&styled, results, now); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(plain.String(), "\x1b[") {
		t.Errorf("plain text has ANSI codes:\n%s", plain.String())
	}
	if got := strings.ReplaceAll(strings.ReplaceAll(styled.String(), "\x1b[1m", ""), "\x1b[0m", ""); got != plain.String() {
		t.Errorf("styled text without its codes differs from the plain text:\n%s\nwant:\n%s", got, plain.String())
	}
	if !strings.HasPrefix(styled.String(), "\x1b[1mEnd of life") || !strings.Contains(styled.String(), "\x1b[1mSources:\x1b[0m") {
		t.Errorf("headings are not bold:\n%q", styled.String())
	}
}
