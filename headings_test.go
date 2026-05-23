package main

import (
	"regexp"
	"strings"
	"testing"
)

var ansiSeq = regexp.MustCompile(`\x1b\[[0-9;?]*[a-zA-Z]`)

func stripANSI(s string) string { return ansiSeq.ReplaceAllString(s, "") }

// headings returns just the heading segments, for concise assertions.
func headings(segs []segment) []segment {
	var hs []segment
	for _, s := range segs {
		if s.heading {
			hs = append(hs, s)
		}
	}
	return hs
}

func TestSplitSimpleHeading(t *testing.T) {
	hs := headings(splitHeadings("# Title"))
	if len(hs) != 1 {
		t.Fatalf("got %d headings, want 1", len(hs))
	}
	if hs[0].level != 1 || hs[0].text != "Title" {
		t.Errorf("got level=%d text=%q, want level=1 text=%q", hs[0].level, hs[0].text, "Title")
	}
}

func TestSplitHeadingLevel(t *testing.T) {
	hs := headings(splitHeadings("### Sub heading"))
	if len(hs) != 1 || hs[0].level != 3 || hs[0].text != "Sub heading" {
		t.Errorf("got %+v, want one level-3 heading 'Sub heading'", hs)
	}
}

func TestSplitPreservesOrderAndBody(t *testing.T) {
	segs := splitHeadings("intro line\n\n# Heading\n\nbody line")
	if len(segs) != 3 {
		t.Fatalf("got %d segments, want 3: %+v", len(segs), segs)
	}
	if segs[0].heading || !strings.Contains(segs[0].text, "intro line") {
		t.Errorf("segment 0 should be body containing 'intro line', got %+v", segs[0])
	}
	if !segs[1].heading || segs[1].text != "Heading" {
		t.Errorf("segment 1 should be heading 'Heading', got %+v", segs[1])
	}
	if segs[2].heading || !strings.Contains(segs[2].text, "body line") {
		t.Errorf("segment 2 should be body containing 'body line', got %+v", segs[2])
	}
}

func TestSplitIgnoresHeadingInFencedCode(t *testing.T) {
	src := "intro\n\n```\n# not a heading\n## also not\n```\n\nafter"
	segs := splitHeadings(src)
	if hs := headings(segs); len(hs) != 0 {
		t.Errorf("found %d headings inside a code fence, want 0: %+v", len(hs), hs)
	}
	joined := ""
	for _, s := range segs {
		joined += s.text
	}
	if !strings.Contains(joined, "# not a heading") {
		t.Error("code-fence content '# not a heading' was lost")
	}
}

func TestSplitIgnoresTildeFencedCode(t *testing.T) {
	src := "~~~\n# not a heading\n~~~"
	if hs := headings(splitHeadings(src)); len(hs) != 0 {
		t.Errorf("found %d headings inside a tilde fence, want 0", len(hs))
	}
}

func TestSplitRequiresSpaceAfterHash(t *testing.T) {
	if hs := headings(splitHeadings("#nospace")); len(hs) != 0 {
		t.Errorf("'#nospace' is not a heading, got %d", len(hs))
	}
}

func TestSplitRejectsMoreThanSixHashes(t *testing.T) {
	if hs := headings(splitHeadings("####### too deep")); len(hs) != 0 {
		t.Errorf("seven hashes is not a heading, got %d", len(hs))
	}
}

func TestSplitStripsClosingHashes(t *testing.T) {
	hs := headings(splitHeadings("## Title ##"))
	if len(hs) != 1 || hs[0].text != "Title" {
		t.Errorf("got %+v, want heading text 'Title' with closing hashes stripped", hs)
	}
}

func TestSplitAllowsUpToThreeLeadingSpaces(t *testing.T) {
	hs := headings(splitHeadings("   # Indented"))
	if len(hs) != 1 || hs[0].text != "Indented" {
		t.Errorf("got %+v, want one heading 'Indented' (3 leading spaces allowed)", hs)
	}
}

func TestSplitFourLeadingSpacesIsNotHeading(t *testing.T) {
	if hs := headings(splitHeadings("    # Code")); len(hs) != 0 {
		t.Errorf("four leading spaces is indented code, not a heading, got %d", len(hs))
	}
}

func TestRenderHeadingH1IsBoxedAndUppercased(t *testing.T) {
	out := stripANSI(renderHeading(1, "hello", 80))
	if !strings.Contains(out, "HELLO") {
		t.Errorf("h1 should be uppercased, got:\n%s", out)
	}
	if !strings.Contains(out, "═") {
		t.Errorf("h1 should have a double border, got:\n%s", out)
	}
	if lines := strings.Count(strings.TrimRight(out, "\n"), "\n") + 1; lines < 3 {
		t.Errorf("boxed heading should span >=3 lines, got %d:\n%s", lines, out)
	}
}

func TestRenderHeadingH3RoundedNotUppercased(t *testing.T) {
	out := stripANSI(renderHeading(3, "Hello", 80))
	if !strings.Contains(out, "Hello") {
		t.Errorf("h3 should preserve case, got:\n%s", out)
	}
	if !strings.Contains(out, "╭") {
		t.Errorf("h3 should have a rounded border, got:\n%s", out)
	}
}

func TestRenderHeadingDeepLevelHasNoBox(t *testing.T) {
	out := stripANSI(renderHeading(4, "Hello", 80))
	for _, corner := range []string{"╔", "┏", "╭", "┌"} {
		if strings.Contains(out, corner) {
			t.Errorf("h4 should not be boxed, found %q in:\n%s", corner, out)
		}
	}
	if !strings.Contains(out, "Hello") {
		t.Errorf("h4 should contain its text, got:\n%s", out)
	}
}

func TestRenderHeadingHugsShortText(t *testing.T) {
	// A short heading should produce a box that hugs the text, not one
	// stretched to the full available width.
	out := stripANSI(renderHeading(1, "Hi", 80))
	for _, line := range strings.Split(strings.TrimRight(out, "\n"), "\n") {
		if w := len([]rune(line)); w > 12 {
			t.Errorf("box should hug short text, but a line is %d cols wide: %q", w, line)
		}
	}
}

func TestRenderHeadingWrapsToWidth(t *testing.T) {
	width := 30
	out := stripANSI(renderHeading(1, strings.Repeat("word ", 30), width))
	for _, line := range strings.Split(strings.TrimRight(out, "\n"), "\n") {
		if w := len([]rune(line)); w > width {
			t.Errorf("line exceeds width %d (got %d): %q", width, w, line)
		}
	}
}
