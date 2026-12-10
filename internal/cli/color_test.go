package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestColorOn(t *testing.T) {
	file, err := os.Create(filepath.Join(t.TempDir(), "out.txt"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = file.Close() }()
	t.Setenv("NO_COLOR", "")
	if colorOn(false, &bytes.Buffer{}) {
		t.Error("a buffer is not a terminal")
	}
	if colorOn(false, file) {
		t.Error("a file is not a terminal")
	}
	if colorOn(true, os.Stdout) {
		t.Error("--no-color must switch colours off")
	}
	t.Setenv("NO_COLOR", "1")
	if colorOn(false, os.Stdout) {
		t.Error("NO_COLOR must switch colours off")
	}
}
