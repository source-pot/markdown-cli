package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderIncludesContent(t *testing.T) {
	md := []byte("# Title\n\nSome **bold** text.\n\n| A | B |\n|---|---|\n| 1 | 2 |\n")

	out, err := render(md, "notty", 80)
	if err != nil {
		t.Fatalf("render returned error: %v", err)
	}
	out = stripANSI(out)

	// The h1 is boxed and uppercased by our heading renderer; the body
	// (bold text, table) still comes through glamour.
	for _, want := range []string{"TITLE", "═", "bold", "A", "B"} {
		if !strings.Contains(out, want) {
			t.Errorf("rendered output missing %q\n---\n%s", want, out)
		}
	}
}

func TestRenderUnknownStyleErrors(t *testing.T) {
	if _, err := render([]byte("# hi"), "no-such-style", 80); err == nil {
		t.Error("expected error for unknown style, got nil")
	}
}

func TestResolveWidthExplicitWins(t *testing.T) {
	if got := resolveWidth(120); got != 120 {
		t.Errorf("resolveWidth(120) = %d, want 120", got)
	}
}

func TestResolveWidthFallsBackWhenNotTTY(t *testing.T) {
	// Test output is not a terminal, so detection fails and we expect the default.
	if got := resolveWidth(0); got != defaultWidth {
		t.Errorf("resolveWidth(0) = %d, want %d", got, defaultWidth)
	}
}

func TestReadSourceFromFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "doc.md")
	if err := os.WriteFile(path, []byte("# hello"), 0o644); err != nil {
		t.Fatal(err)
	}

	data, err := readSource(path)
	if err != nil {
		t.Fatalf("readSource returned error: %v", err)
	}
	if string(data) != "# hello" {
		t.Errorf("readSource = %q, want %q", data, "# hello")
	}
}

func TestReadSourceMissingFile(t *testing.T) {
	if _, err := readSource(filepath.Join(t.TempDir(), "absent.md")); err == nil {
		t.Error("expected error for missing file, got nil")
	}
}
