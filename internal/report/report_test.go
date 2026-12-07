package report

import (
	"bytes"
	"testing"
	"time"

	"github.com/FarukValjevac/stackexpiry/internal/detect"
	"github.com/FarukValjevac/stackexpiry/internal/eol"
	"github.com/FarukValjevac/stackexpiry/internal/match"
	"github.com/FarukValjevac/stackexpiry/internal/testkit"
)

var now = time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)

func date(s string) eol.Date {
	t, _ := time.Parse(time.DateOnly, s)
	return eol.Date{Time: t}
}

func TestStatus(t *testing.T) {
	for d, want := range map[string]string{"2026-12-06": "ended", "2026-12-07": "in 1 day", "2026-12-08": "in 2 days", "2025-01-01": "ended"} {
		if got := Status(date(d), now); got != want {
			t.Errorf("Status(%s) = %q, want %q", d, got, want)
		}
	}
	if got := Status(eol.Date{}, now); got != "" {
		t.Errorf("Status(zero) = %q, want empty", got)
	}
}

func TestText(t *testing.T) {
	go1 := func(v, value string, c detect.Confidence, line int) detect.Finding {
		return detect.Finding{Product: "go", Value: value, Version: v, Confidence: c, File: "go.mod", Line: line}
	}
	src := "https://endoflife.date/go"
	results := []match.Result{
		{Finding: go1("1.24.0", "go 1.24.0", detect.Range, 3), Label: "Go", Cycle: "1.24", EOL: date("2026-02-10"), Source: src},
		{Finding: go1("1.25.3", "toolchain go1.25.3", detect.Exact, 5), Label: "Go", Cycle: "1.25", EOL: date("2027-08-19"), Source: src},
		{Finding: go1("1.27", "go 1.27", detect.Range, 3), Label: "Go", Cycle: "1.27", Source: src},
		{Finding: go1("1.11", "go 1.11", detect.Range, 3), Label: "Go", Source: src, Note: "no Go release cycle matches 1.11"},
	}
	var out bytes.Buffer
	if err := Text(&out, results, now); err != nil {
		t.Fatal(err)
	}
	testkit.Golden(t, "testdata/text.golden", out.Bytes())
}

func TestTextEmpty(t *testing.T) {
	var out bytes.Buffer
	if err := Text(&out, nil, now); err != nil || out.String() != "No runtime versions found.\n" {
		t.Errorf("got %q, %v", out.String(), err)
	}
}

func TestState(t *testing.T) {
	until := time.Date(2027, 6, 6, 0, 0, 0, 0, time.UTC)
	r := func(cycle, eolDate string) match.Result {
		res := match.Result{Cycle: cycle}
		if eolDate != "" {
			res.EOL = date(eolDate)
		}
		return res
	}
	for _, tt := range []struct {
		r     match.Result
		until time.Time
		want  string
	}{
		{r("", ""), until, StateUnmatched},
		{r("20", ""), until, StateNoDate},
		{r("18", "2025-04-30"), until, StateEnded},
		{r("20", "2027-04-30"), until, StateDue},
		{r("22", "2027-10-31"), until, StateLater},
		{r("22", "2027-10-31"), time.Time{}, StateDue},
	} {
		if got := State(tt.r, tt.until, now); got != tt.want {
			t.Errorf("State(%+v, %v) = %q, want %q", tt.r, tt.until, got, tt.want)
		}
	}
}

func TestWhere(t *testing.T) {
	for _, tt := range [][3]string{
		{"services/api", "go.mod", "services/api/go.mod"},
		{"./api/", "go.mod", "api/go.mod"},
		{"https://github.com/o/r.git", "go.mod", "https://github.com/o/r/go.mod"},
		{"file:///tmp/r/", "a/go.mod", "file:///tmp/r/a/go.mod"},
	} {
		if got := Where(tt[0], tt[1]); got != tt[2] {
			t.Errorf("Where(%q, %q) = %q, want %q", tt[0], tt[1], got, tt[2])
		}
	}
}
