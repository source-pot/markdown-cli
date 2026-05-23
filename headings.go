package main

import (
	"regexp"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// segment is one ordered piece of a markdown document: either a run of body
// lines (rendered by glamour) or a single ATX heading (rendered as a box).
type segment struct {
	heading bool
	level   int    // 1-6, meaningful only when heading is true
	text    string // heading text without markers, or raw body markdown
}

var (
	// headingRe matches an ATX heading: up to 3 leading spaces, 1-6 hashes,
	// then either end-of-line or whitespace followed by the heading text.
	headingRe = regexp.MustCompile(`^ {0,3}(#{1,6})([ \t]+.*)?$`)
	// closingHashesRe matches an optional trailing "##" closing sequence.
	closingHashesRe = regexp.MustCompile(`[ \t]+#+[ \t]*$`)
	// fenceOpenRe matches the start of a fenced code block (``` or ~~~).
	fenceOpenRe = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})")
)

// splitHeadings splits markdown source into ordered segments, separating ATX
// headings from body content. A "#" inside a fenced code block is body, not a
// heading.
func splitHeadings(markdown string) []segment {
	lines := strings.Split(markdown, "\n")
	var segs []segment
	var body []string

	flush := func() {
		if len(body) > 0 {
			segs = append(segs, segment{text: strings.Join(body, "\n")})
			body = nil
		}
	}

	inFence := false
	var fenceChar byte
	var fenceLen int

	for _, line := range lines {
		switch {
		case inFence:
			body = append(body, line)
			if isFenceClose(line, fenceChar, fenceLen) {
				inFence = false
			}
		case fenceOpenRe.MatchString(line):
			run := fenceOpenRe.FindStringSubmatch(line)[1]
			inFence, fenceChar, fenceLen = true, run[0], len(run)
			body = append(body, line)
		default:
			if level, text, ok := parseHeading(line); ok {
				flush()
				segs = append(segs, segment{heading: true, level: level, text: text})
			} else {
				body = append(body, line)
			}
		}
	}
	flush()
	return segs
}

// parseHeading reports whether line is an ATX heading, returning its level and
// cleaned text.
func parseHeading(line string) (level int, text string, ok bool) {
	m := headingRe.FindStringSubmatch(line)
	if m == nil {
		return 0, "", false
	}
	text = strings.TrimSpace(m[2])
	text = strings.TrimSpace(closingHashesRe.ReplaceAllString(text, ""))
	return len(m[1]), text, true
}

// isFenceClose reports whether line closes a fence opened with minLen runs of
// char (a line of only that character, at least as long as the opener).
func isFenceClose(line string, char byte, minLen int) bool {
	s := strings.TrimRight(strings.TrimLeft(line, " "), " \t")
	if len(s) < minLen {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] != char {
			return false
		}
	}
	return true
}

// renderHeading renders a heading as a styled box (h1-h3) or styled text
// (h4-h6), wrapped to fit within width columns.
func renderHeading(level int, text string, width int) string {
	color := headingColor(level)

	if level >= 4 {
		return lipgloss.NewStyle().Bold(true).Foreground(color).Render("▸ " + text)
	}

	display := text
	if level <= 2 {
		display = strings.ToUpper(text)
	}

	style := lipgloss.NewStyle().
		Bold(true).
		Border(borderForLevel(level)).
		BorderForeground(color).
		Foreground(color).
		Padding(0, 1)

	// Hug the text by default; only constrain (and so wrap) when the heading
	// is wider than the space available. 4 = 2 border + 2 padding columns.
	if maxInner := width - 4; maxInner > 0 && lipgloss.Width(display) > maxInner {
		style = style.Width(maxInner)
	}

	return style.Render(display)
}

func borderForLevel(level int) lipgloss.Border {
	switch level {
	case 1:
		return lipgloss.DoubleBorder()
	case 2:
		return lipgloss.ThickBorder()
	default:
		return lipgloss.RoundedBorder()
	}
}

// headingColor returns an adaptive (light/dark aware) colour per heading level,
// fading for deeper levels.
func headingColor(level int) lipgloss.AdaptiveColor {
	palette := []lipgloss.AdaptiveColor{
		{Light: "#5A2CA0", Dark: "#C4A7E7"}, // h1 purple
		{Light: "#1E6FBF", Dark: "#7AA2F7"}, // h2 blue
		{Light: "#2E7D32", Dark: "#9ECE6A"}, // h3 green
		{Light: "#9A6700", Dark: "#E0AF68"}, // h4 amber
		{Light: "#6E6E6E", Dark: "#9AA0A6"}, // h5 grey
		{Light: "#6E6E6E", Dark: "#9AA0A6"}, // h6 grey
	}
	if level < 1 || level > len(palette) {
		level = len(palette)
	}
	return palette[level-1]
}
