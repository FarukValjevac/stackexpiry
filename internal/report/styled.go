package report

import (
	"fmt"
	"io"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/FarukValjevac/stackexpiry/internal/match"
)

// groups says how a terminal shows each state, in the order of the report. States without a colour have no symbol.
var groups = []struct {
	state, heading, symbol string
	color                  func(Style, string) string
}{
	{StateEnded, "Ended", "✗", Style.Red},
	{StateDue, "Due", "!", Style.Yellow},
	{StateLater, "Later", "✓", Style.Green},
	{StateNoDate, "No date", "", nil},
	{StateUnmatched, "Unmatched", "", nil},
}

// Text writes results as Text does. With s.On it groups the rows under a heading per state and marks them for a
// terminal; until is the end of the window, as in State.
func (s Style) Text(w io.Writer, results []match.Result, until, now time.Time) error {
	if !s.On || len(results) == 0 {
		return Text(w, results, now)
	}
	rs, sources := rows(results, now)
	states := make([]string, len(rs))
	for i := range rs {
		r := &rs[i]
		states[i] = State(results[i], until, now)
		for _, g := range groups {
			if g.state == states[i] && g.symbol != "" {
				r.status = g.symbol + " " + r.status
			}
		}
		r.found, r.where, r.confidence = printable(r.found), printable(r.where), printable(r.confidence)
	}
	lines, err := table(rs)
	if err != nil {
		return err
	}
	header := lines[0]
	fmt.Fprintln(w, "  "+s.Bold(header))
	for _, g := range groups {
		if !slices.Contains(states, g.state) {
			continue
		}
		fmt.Fprintln(w, "\n"+s.Bold(g.heading))
		for i, r := range rs {
			if states[i] != g.state {
				continue
			}
			// The columns are aligned as plain text; colour them from right to left, so the codes move no column
			// that is still to come.
			line := recolor(lines[i+1], strings.Index(header, "Where"), r.where, s.Dim)
			if g.color != nil {
				line = recolor(line, strings.Index(header, "Status"), r.status, func(t string) string { return g.color(s, t) })
				line = recolor(line, 0, r.end, s.Dim)
			}
			fmt.Fprintln(w, "  "+line)
			if r.fix != "" {
				fmt.Fprintln(w, "    fix: "+r.fix)
			}
		}
	}
	return writeSources(w, sources, s)
}

// Summary writes how many results are in each state that occurs. It writes nothing when s.On is false or there are no
// results.
func (s Style) Summary(w io.Writer, results []match.Result, until, now time.Time) {
	if !s.On || len(results) == 0 {
		return
	}
	counts := map[string]int{}
	for _, r := range results {
		counts[State(r, until, now)]++
	}
	fmt.Fprintf(w, "\n%s\n%s\n", strings.Repeat("─", 40), s.Bold("Summary"))
	for _, g := range groups {
		if counts[g.state] == 0 {
			continue
		}
		line := fmt.Sprintf("%1s %-9s  %4d", g.symbol, g.heading, counts[g.state])
		if g.color != nil {
			line = g.color(s, line)
		}
		fmt.Fprintln(w, "  "+line)
	}
}

// recolor colours text, which starts at column col of line. Columns count characters, not bytes.
func recolor(line string, col int, text string, color func(string) string) string {
	r := []rune(line)
	return string(r[:col]) + color(text) + string(r[col+len([]rune(text)):])
}

// printable replaces control characters from scanned files, which would break the columns and the colours.
func printable(text string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, text)
}
