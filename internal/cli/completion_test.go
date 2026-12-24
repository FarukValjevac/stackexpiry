package cli

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
	"testing"
)

// TestCompletionCoversUsage fails when the usage text has a command, or a flag of a command, that a completion script
// does not offer there.
func TestCompletionCoversUsage(t *testing.T) {
	sections := strings.Split(usage, "\n  stackexpiry ")[1:]
	flags := regexp.MustCompile(`(?m)(?:\[|^ +)--([a-z-]+)`)
	variables := regexp.MustCompile(`local (\w+)=["']([^"']*)["']`)
	for _, tt := range []struct{ shell, version, command, flag string }{ // how each script offers them
		{"bash", `words="scan .*--version"`, `commands="[^"]*\b%s\b`, `\b%s:-\*.* words="[^"]*--%s[ "]`},
		{"zsh", `'--version\[`, `(?m)^ +%s\\:`, `(?m)^ +%s\)[^;]*--%s[=[]`},
		{"fish", `__fish_use_subcommand -l version `, `__fish_use_subcommand -a %s `, `__stackexpiry_command [^']*\b%s\b[^']*' -l %s `},
	} {
		t.Run(tt.shell, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := Run([]string{"completion", tt.shell}, &stdout, &stderr); code != 0 {
				t.Fatalf("exit code %d: %s", code, stderr.String())
			}
			script := stdout.String()
			for _, v := range variables.FindAllStringSubmatch(script, -1) {
				script = strings.ReplaceAll(script, "$"+v[1], v[2])
			}
			check := func(name, pattern string) {
				if !regexp.MustCompile(pattern).MatchString(script) {
					t.Errorf("%s is missing", name)
				}
			}
			for _, section := range sections {
				command := strings.Fields(section)[0]
				if command == "--version" {
					check(command, tt.version)
					continue
				}
				check(command, fmt.Sprintf(tt.command, command))
				for _, m := range flags.FindAllStringSubmatch(section, -1) {
					check(command+" --"+m[1], fmt.Sprintf(tt.flag, command, m[1]))
				}
			}
		})
	}
}
