package cli

import (
	"bytes"
	"fmt"
	"regexp"
	"testing"
)

// TestCompletionCoversUsage fails when the usage text has a command or flag that a completion script lacks.
func TestCompletionCoversUsage(t *testing.T) {
	commands := regexp.MustCompile(`(?m)^  stackexpiry ([a-z]+)`).FindAllStringSubmatch(usage, -1)
	flags := regexp.MustCompile(`--([a-z][a-z-]*)`).FindAllStringSubmatch(usage, -1)
	if len(commands) == 0 || len(flags) == 0 {
		t.Fatalf("found %d commands and %d flags in the usage text", len(commands), len(flags))
	}
	for _, tt := range []struct{ shell, command, flag string }{ // how each script offers a command and a flag
		{"bash", `commands="[^"]*\b%s\b`, `--%s[ "]`},
		{"zsh", `(?m)^ +%s\\:`, `--%s(=|\[)`},
		{"fish", ` -a %s `, ` -l %s `},
	} {
		t.Run(tt.shell, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := Run([]string{"completion", tt.shell}, &stdout, &stderr); code != 0 {
				t.Fatalf("exit code %d: %s", code, stderr.String())
			}
			offers := func(pattern, name string) bool {
				return regexp.MustCompile(fmt.Sprintf(pattern, name)).Match(stdout.Bytes())
			}
			for _, m := range commands {
				if !offers(tt.command, m[1]) {
					t.Errorf("command %s is missing", m[1])
				}
			}
			for _, m := range flags {
				if !offers(tt.flag, m[1]) {
					t.Errorf("flag --%s is missing", m[1])
				}
			}
		})
	}
}
