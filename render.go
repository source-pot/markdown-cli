package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/glamour"
)

// docMargin is the left indent glamour applies to body content; headings are
// indented to match so their left edge lines up.
const docMargin = 2

// render turns markdown bytes into styled, terminal-ready output. Headings are
// rendered as boxes (see renderHeading) and everything else by glamour, with
// the pieces stitched back together in source order.
func render(markdown []byte, style string, width int) (string, error) {
	r, err := newGlamour(style, width)
	if err != nil {
		return "", err
	}

	var blocks []string
	for _, seg := range splitHeadings(string(markdown)) {
		if seg.heading {
			box := renderHeading(seg.level, seg.text, width-docMargin)
			blocks = append(blocks, indent(box, docMargin))
			continue
		}

		body, err := r.Render(seg.text)
		if err != nil {
			return "", err
		}
		if trimmed := strings.Trim(body, "\n"); trimmed != "" {
			blocks = append(blocks, trimmed)
		}
	}

	return strings.Join(blocks, "\n\n") + "\n", nil
}

// newGlamour builds a glamour renderer for body content. An empty or "auto"
// style selects automatic light/dark detection; any other value is a named
// standard style.
func newGlamour(style string, width int) (*glamour.TermRenderer, error) {
	opts := []glamour.TermRendererOption{glamour.WithWordWrap(width)}
	if style == "" || style == "auto" {
		opts = append(opts, glamour.WithAutoStyle())
	} else {
		opts = append(opts, glamour.WithStandardStyle(style))
	}

	r, err := glamour.NewTermRenderer(opts...)
	if err != nil {
		return nil, fmt.Errorf("creating renderer: %w", err)
	}
	return r, nil
}

// indent prefixes every line of s with n spaces.
func indent(s string, n int) string {
	pad := strings.Repeat(" ", n)
	return pad + strings.ReplaceAll(s, "\n", "\n"+pad)
}
