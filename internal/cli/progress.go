package cli

import "io"

// progress shows what a scan is waiting for in one line that the next one replaces. It wraps stderr: everything
// written through it clears the line first. When stderr is not a terminal, it shows nothing.
type progress struct {
	w         io.Writer
	on, shown bool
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
	p.shown = true
}

// clear removes the line; call it before writing to stdout, which may be the same terminal.
func (p *progress) clear() {
	if p.shown {
		_, _ = io.WriteString(p.w, "\r\x1b[K")
		p.shown = false
	}
}

func (p *progress) Write(b []byte) (int, error) {
	p.clear()
	return p.w.Write(b)
}
