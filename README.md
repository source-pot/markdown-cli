# mdr

A small command-line tool that renders Markdown files as styled output in your terminal.

It reads a `.md` file (or stdin), renders it with colour, bold/italic, tables, quotes and code blocks, and shows it in a built-in scrolling pager - a bit like `glow` or `less`, but focused and self-contained. Headings are drawn as bordered boxes so the hierarchy is easy to scan.

```
╔═════════════╗   ┏━━━━━━━━━━━━━┓   ╭───────────────╮
║ HEADING ONE ║   ┃ HEADING TWO ┃   │ Heading Three │
╚═════════════╝   ┗━━━━━━━━━━━━━┛   ╰───────────────╯
```

## Features

- Headings rendered as boxes that hug the text: h1 double border, h2 thick, h3 rounded (h1/h2 bold + uppercase). Deeper headings render as styled text.
- Bold, italic, blockquotes, tables, lists, links and syntax-highlighted code blocks (via [glamour](https://github.com/charmbracelet/glamour)).
- Automatic light/dark theme detection, overridable.
- Wraps to the full width of your terminal.
- Built-in pager with scrolling and `q` to quit, used automatically for long documents. Pipes and redirects print plainly instead.

## Requirements

- [Go](https://go.dev/dl/) **1.26 or newer** - needed to build the binary. Nothing else; the result is a single static executable with no runtime dependencies.
- A terminal that supports ANSI colour (basically all of them). Colour and the pager are used only when output is an interactive terminal; piping or redirecting falls back to plain text.

## Install

Clone or download this repository, then from its directory run:

```sh
./install.sh                 # installs to /usr/local/bin (default)
./install.sh ~/.local/bin    # or pick your own directory
```

The script builds an optimised binary and copies it into place. It only asks for `sudo` if the target directory isn't writable, and it'll warn you (with the exact line to add) if the chosen directory isn't on your `PATH`.

You can also set the destination with an environment variable:

```sh
INSTALL_DIR=~/bin ./install.sh
```

### Build manually

If you'd rather not use the script:

```sh
go build -o mdr .
```

This produces an `mdr` binary in the current directory that you can move wherever you like.

## Uninstall

```sh
./uninstall.sh                 # removes from /usr/local/bin (default)
./uninstall.sh ~/.local/bin    # or wherever you installed it
```

Point it at the **same** location you installed to. If nothing's there, it just says so and exits cleanly.

## Usage

```sh
mdr README.md            # render a file
cat README.md | mdr      # render from stdin
mdr - < README.md        # explicit stdin
```

### Options

| Flag | Default | Description |
| --- | --- | --- |
| `-style <name>` | `auto` | Theme: `auto`, `dark`, `light`, `notty`, `dracula`, and others. `auto` matches your terminal's light/dark background. |
| `-width <cols>` | `0` | Wrap width in columns. `0` detects the terminal width. |
| `-no-pager` | off | Print straight to stdout instead of opening the pager. |

Examples:

```sh
mdr -style dark notes.md     # force the dark theme
mdr -width 100 notes.md      # wrap at 100 columns
mdr -no-pager notes.md       # print without the pager
```

### Pager keys

When the pager opens (long document in an interactive terminal):

| Key | Action |
| --- | --- |
| `↑` / `↓`, `j` / `k` | Scroll one line |
| `PgUp` / `PgDn`, `Space` | Scroll one page |
| `g` / `G`, `Home` / `End` | Jump to top / bottom |
| `q`, `Esc`, `Ctrl-C` | Quit |
