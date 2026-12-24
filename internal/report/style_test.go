package report

import (
	"bytes"
	"regexp"
	"strings"
	"testing"
	"time"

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

// ansi matches the codes Style writes.
var ansi = regexp.MustCompile("\x1b\\[[0-9;]*m")

// oneOfEach has two ended results and one of every other state, for a window that ends on styledUntil.
func oneOfEach() []match.Result {
	node := func(cycle, value, file string, line int, end string) match.Result {
		r := match.Result{
			Finding: detect.Finding{Product: "nodejs", Value: value, Confidence: detect.Exact, File: file, Line: line},
			Label:   "Node.js", Cycle: cycle, Source: "https://endoflife.date/nodejs",
		}
		if end != "" {
			r.EOL = date(end)
		}
		return r
	}
	unmatched := node("", "99", "e", 5, "")
	unmatched.Note = "names no version"
	ended := node("18", "18", "a", 1, "2025-04-30")
	ended.Fix = "Move to Node.js 24."
	return []match.Result{
		unmatched, ended, node("20", "v20.1.0", "web/.nvmrc", 1, "2026-04-30"), node("22", "22", "b", 2, "2027-04-30"),
		node("24", "24", "c", 3, "2028-04-30"), node("26", "26", "d", 4, ""),
	}
}

var styledUntil = time.Date(2027, 12, 6, 0, 0, 0, 0, time.UTC)

func TestStyledText(t *testing.T) {
	var out bytes.Buffer
	if err := (Style{On: true}).Text(&out, oneOfEach(), styledUntil, now); err != nil {
		t.Fatal(err)
	}
	plain := `  End of life    Status         Uses        Found    Where         Confidence

Ended
  2025-04-30     ✗ ended        Node.js 18  18       a:1           exact
    fix: Move to Node.js 24.
  2026-04-30     ✗ ended        Node.js 20  v20.1.0  web/.nvmrc:1  exact

Due
  2027-04-30     ! in 145 days  Node.js 22  22       b:2           exact

Later
  2028-04-30     ✓ in 511 days  Node.js 24  24       c:3           exact

No date
  not announced                 Node.js 26  26       d:4           exact

Unmatched
  unknown                       Node.js     99       e:5           names no version

Sources:
  Node.js  https://endoflife.date/nodejs
`
	if got := ansi.ReplaceAllString(out.String(), ""); got != plain {
		t.Errorf("styled text without its codes:\n%s\nwant:\n%s", got, plain)
	}
	for _, want := range []string{
		"\x1b[1mEnd of life ", "\x1b[1mEnded\x1b[0m\n", "\x1b[1mNo date\x1b[0m\n", "\x1b[1mSources:\x1b[0m\n",
		"\x1b[1;31m✗ ended\x1b[0m  ", "\x1b[33m! in 145 days\x1b[0m  ", "\x1b[32m✓ in 511 days\x1b[0m  ",
		"\n  \x1b[2m2025-04-30\x1b[0m  ", "\x1b[2mweb/.nvmrc:1\x1b[0m  exact", "\x1b[2mhttps://endoflife.date/nodejs\x1b[0m\n",
		"\n  not announced                 Node.js 26", "\n  unknown                       Node.js ",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("styled text lacks %q:\n%q", want, out.String())
		}
	}
}

func TestStyledTextLeavesOutEmptyGroups(t *testing.T) {
	var out bytes.Buffer
	if err := (Style{On: true}).Text(&out, oneOfEach()[1:2], styledUntil, now); err != nil {
		t.Fatal(err)
	}
	for _, heading := range []string{"Due", "Later", "No date", "Unmatched"} {
		if strings.Contains(out.String(), heading) {
			t.Errorf("heading %q without rows:\n%s", heading, out.String())
		}
	}
}

// A scanned file can hold any characters; they must not break the columns or reach the terminal as codes.
func TestStyledTextControlCharacters(t *testing.T) {
	results := oneOfEach()[1:2]
	results[0].Value = "1\n8\t\x1b[32m\xff"
	var out bytes.Buffer
	if err := (Style{On: true}).Text(&out, results, styledUntil, now); err != nil {
		t.Fatal(err)
	}
	if want := "Node.js 18  1 8  [32m\ufffd  \x1b[2ma:1\x1b[0m    exact\n"; !strings.Contains(out.String(), want) {
		t.Errorf("got %q, want it to contain %q", out.String(), want)
	}
}

func TestStyleOff(t *testing.T) {
	var plain, off bytes.Buffer
	if err := Text(&plain, oneOfEach(), now); err != nil {
		t.Fatal(err)
	}
	if err := (Style{}).Text(&off, oneOfEach(), styledUntil, now); err != nil {
		t.Fatal(err)
	}
	Style{}.Summary(&off, oneOfEach(), styledUntil, now)
	if off.String() != plain.String() {
		t.Errorf("style off:\n%s\nwant the plain text:\n%s", off.String(), plain.String())
	}
}

func TestSummary(t *testing.T) {
	var out bytes.Buffer
	Style{On: true}.Summary(&out, oneOfEach(), styledUntil, now)
	want := "\n" + strings.Repeat("─", 40) + "\n\x1b[1mSummary\x1b[0m\n" +
		"  \x1b[1;31m✗ Ended         2\x1b[0m\n" +
		"  \x1b[33m! Due           1\x1b[0m\n" +
		"  \x1b[32m✓ Later         1\x1b[0m\n" +
		"    No date       1\n" +
		"    Unmatched     1\n"
	if out.String() != want {
		t.Errorf("got:\n%q\nwant:\n%q", out.String(), want)
	}

	out.Reset()
	Style{On: true}.Summary(&out, oneOfEach()[1:2], styledUntil, now)
	if got := out.String(); !strings.Contains(got, "Ended") || strings.Contains(got, "Due") || strings.Contains(got, "Unmatched") {
		t.Errorf("want only the states that occur, got:\n%s", got)
	}

	out.Reset()
	Style{On: true}.Summary(&out, nil, styledUntil, now)
	if out.Len() != 0 {
		t.Errorf("no results: got %q, want nothing", out.String())
	}
}
