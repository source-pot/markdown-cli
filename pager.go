package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"golang.org/x/term"
)

// shouldPage reports whether rendered output warrants the interactive pager:
// only when stdout is a terminal and the content is taller than it.
func shouldPage(content string) bool {
	if !term.IsTerminal(int(os.Stdout.Fd())) {
		return false
	}
	_, height, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil || height <= 0 {
		return false
	}
	return strings.Count(content, "\n") >= height
}

// runPager displays content in a scrolling, full-screen viewport that the user
// quits with q. title labels the source in the status bar.
func runPager(content, title string) error {
	opts := []tea.ProgramOption{tea.WithAltScreen()}
	// When the markdown arrived on stdin, that pipe can't also supply key
	// events, so read input straight from the terminal instead.
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		opts = append(opts, tea.WithInputTTY())
	}

	_, err := tea.NewProgram(newPager(content, title), opts...).Run()
	return err
}

type pager struct {
	title    string
	content  string
	viewport viewport.Model
	ready    bool
}

func newPager(content, title string) pager {
	return pager{title: title, content: content}
}

func (p pager) Init() tea.Cmd { return nil }

func (p pager) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "esc", "ctrl+c":
			return p, tea.Quit
		case "g", "home":
			p.viewport.GotoTop()
		case "G", "end":
			p.viewport.GotoBottom()
		}
	case tea.WindowSizeMsg:
		footerHeight := lipgloss.Height(p.footerView())
		if !p.ready {
			p.viewport = viewport.New(msg.Width, msg.Height-footerHeight)
			p.viewport.SetContent(p.content)
			p.ready = true
		} else {
			p.viewport.Width = msg.Width
			p.viewport.Height = msg.Height - footerHeight
		}
	}

	var cmd tea.Cmd
	p.viewport, cmd = p.viewport.Update(msg)
	return p, cmd
}

func (p pager) View() string {
	if !p.ready {
		return "\n  loading..."
	}
	return p.viewport.View() + "\n" + p.footerView()
}

var (
	titleStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("252")).Bold(true)
	hintStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
)

// footerView renders a one-line status bar: source on the left, key hints and
// scroll position on the right.
func (p pager) footerView() string {
	left := titleStyle.Render(" " + p.title)

	percent := int(p.viewport.ScrollPercent() * 100)
	right := hintStyle.Render(fmt.Sprintf("%3d%%  ↑/↓ scroll · g/G top/bottom · q quit ", percent))

	gap := p.viewport.Width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		gap = 1
	}
	return left + strings.Repeat(" ", gap) + right
}
