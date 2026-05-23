package main

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// sized returns a pager that has received an initial window size, so its
// viewport is initialised and ready to render.
func sized(content, title string) tea.Model {
	p := newPager(content, title)
	m, _ := p.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	return m
}

func TestPagerShowsContentAndTitle(t *testing.T) {
	view := sized("UNIQUE_MARKER_TEXT", "src.md").View()

	if !strings.Contains(view, "UNIQUE_MARKER_TEXT") {
		t.Errorf("view missing content:\n%s", view)
	}
	if !strings.Contains(view, "src.md") {
		t.Errorf("view missing title:\n%s", view)
	}
}

func TestPagerQuitKeys(t *testing.T) {
	for _, key := range []tea.KeyMsg{
		{Type: tea.KeyRunes, Runes: []rune{'q'}},
		{Type: tea.KeyEsc},
		{Type: tea.KeyCtrlC},
	} {
		_, cmd := sized("hi", "t").Update(key)
		if cmd == nil {
			t.Errorf("key %q produced no command", key)
			continue
		}
		if _, ok := cmd().(tea.QuitMsg); !ok {
			t.Errorf("key %q did not quit, got %T", key, cmd())
		}
	}
}

func TestShouldPageFalseWhenNotTTY(t *testing.T) {
	// Test output is not a terminal, so paging must always be declined,
	// regardless of how tall the content is.
	if shouldPage(strings.Repeat("line\n", 1000)) {
		t.Error("shouldPage should be false when stdout is not a TTY")
	}
}

func TestSourceName(t *testing.T) {
	for in, want := range map[string]string{"": "stdin", "-": "stdin", "doc.md": "doc.md"} {
		if got := sourceName(in); got != want {
			t.Errorf("sourceName(%q) = %q, want %q", in, got, want)
		}
	}
}
