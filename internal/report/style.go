package report

// Style adds ANSI colours to text for a terminal. With On false every method returns the text unchanged, so output to
// a pipe, a file or CI stays plain. The colours are shared with pq-readiness: ended bold red, due yellow, later green,
// paths and sources dim, headings bold.
type Style struct{ On bool }

func (s Style) wrap(code, text string) string {
	if !s.On || text == "" {
		return text
	}
	return "\x1b[" + code + "m" + text + "\x1b[0m"
}

// Bold is for headings.
func (s Style) Bold(text string) string { return s.wrap("1", text) }

// Dim is for paths, sources and dates.
func (s Style) Dim(text string) string { return s.wrap("2", text) }

// Red is for what has ended; it is bold too.
func (s Style) Red(text string) string { return s.wrap("1;31", text) }

// Yellow is for what is due within the window.
func (s Style) Yellow(text string) string { return s.wrap("33", text) }

// Green is for what is supported beyond the window.
func (s Style) Green(text string) string { return s.wrap("32", text) }
