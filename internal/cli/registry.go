package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/FarukValjevac/stackexpiry/internal/registry"
)

// registryCheck validates every deadline file in dir and prints one line per problem.
func registryCheck(dir string, stdout, stderr io.Writer) int {
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		fmt.Fprintf(stderr, "no registry folder at %s\n", dir)
		return 1
	}
	files, problems := registry.Load(os.DirFS(dir))
	for _, p := range problems {
		fmt.Fprintln(stdout, filepath.Join(dir, p.String()))
	}
	if len(problems) > 0 {
		fmt.Fprintf(stdout, "%d problems; see CONTRIBUTING.md, section Deadlines\n", len(problems))
		return 1
	}
	fmt.Fprintf(stdout, "%d deadline files OK\n", len(files))
	return 0
}
