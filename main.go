// Command mdr renders a markdown file (or stdin) as styled terminal output.
package main

import (
	"flag"
	"fmt"
	"os"

	"golang.org/x/term"
)

// defaultWidth is used to wrap output when the terminal width can't be
// detected (for example when output is redirected to a file).
const defaultWidth = 80

func main() {
	style := flag.String("style", "auto", "rendering style: auto, dark, light, notty, dracula, ...")
	width := flag.Int("width", 0, "wrap width in columns (0 = detect from terminal)")
	noPager := flag.Bool("no-pager", false, "print straight to stdout instead of using the pager")
	flag.Usage = usage
	flag.Parse()

	if err := run(flag.Arg(0), *style, resolveWidth(*width), *noPager); err != nil {
		fmt.Fprintln(os.Stderr, "mdr:", err)
		os.Exit(1)
	}
}

func run(path, style string, width int, noPager bool) error {
	markdown, err := readSource(path)
	if err != nil {
		return err
	}

	out, err := render(markdown, style, width)
	if err != nil {
		return err
	}

	if noPager || !shouldPage(out) {
		fmt.Print(out)
		return nil
	}
	return runPager(out, sourceName(path))
}

// sourceName labels the input for the pager status bar.
func sourceName(path string) string {
	if path == "" || path == "-" {
		return "stdin"
	}
	return path
}

// resolveWidth honours an explicit width, otherwise uses the full terminal
// width, falling back to defaultWidth when output is not a TTY.
func resolveWidth(explicit int) int {
	if explicit > 0 {
		return explicit
	}

	w, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil || w <= 0 {
		return defaultWidth
	}
	return w
}

func usage() {
	fmt.Fprintf(os.Stderr, "Usage: mdr [flags] [file]\n\n")
	fmt.Fprintf(os.Stderr, "Renders a markdown file (or stdin) as styled terminal output.\n\n")
	flag.PrintDefaults()
}
