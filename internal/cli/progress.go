package cli

import (
	"io"
	"strings"
)

// progress shows what a scan is waiting for in one line that the next one replaces. It wraps stderr: everything
// written through it clears the line first. When stderr is not a terminal, it shows nothing.
type progress struct {
	w     io.Writer
	on    bool
	width int // of the line on screen, 0 if there is none; texts are ASCII
}

func newProgress(stderr io.Writer) *progress {
	return &progress{w: stderr, on: terminal(stderr)}
}

// show replaces the line with text.
func (p *progress) show(text string) {
	if !p.on {
		return
	}
	p.clear()
	_, _ = io.WriteString(p.w, text)
	p.width = len(text)
}

// clear overwrites the line with spaces, so the output stays plain text without escape codes. Call it before writing to
// stdout, which may be the same terminal.
func (p *progress) clear() {
	if p.width > 0 {
		_, _ = io.WriteString(p.w, "\r"+strings.Repeat(" ", p.width)+"\r")
		p.width = 0
	}
}

func (p *progress) Write(b []byte) (int, error) {
	p.clear()
	return p.w.Write(b)
}
