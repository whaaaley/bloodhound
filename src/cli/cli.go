// Package cli runs cant's commands, and alone prints and picks exit codes.
package cli

import (
	"fmt"
	"io"

	"github.com/whaaaley/cant/src/modules"
)

const page = `NAME
    cant - measures how much a text reads like an AI wrote it

SYNOPSIS
    cant <file>...
    cant -
    cant --version
    cant help

DESCRIPTION
    Each file gets one line: its score, higher for an AI's text, and
    its name. A - reads standard input. No model is asked, no text
    leaves the computer, and the same text gives the same score.

OPTIONS
    --version, -v
        Print the version cant was built at, such as v0.1.4, or
        (devel) for a build outside a release.

    help, --help
        Print this page.

EXIT STATUS
    0    every text was measured
    2    a file could not be read, for the reason on stderr
`

// Run answers one call of cant.
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	stop := func(reason, next string) int {
		fmt.Fprintf(stderr, "cant: %s\nnext: %s\n", reason, next)
		return 2
	}
	if len(args) == 1 && (args[0] == "help" || args[0] == "--help") {
		fmt.Fprint(stdout, page)
		return 0
	}
	if len(args) == 1 && (args[0] == "--version" || args[0] == "-v") {
		fmt.Fprintln(stdout, "cant", version())
		return 0
	}
	if len(args) == 0 {
		return stop("no file named", "run cant <file>, or cant help for the full usage")
	}
	for _, name := range args {
		text, err := read(name, stdin)
		if err != nil {
			return stop(err.Error(), "name a file that can be read")
		}
		fmt.Fprintf(stdout, "%.3f  %s\n", score(text), name)
	}
	return 0
}

func score(text string) float64 {
	sum := 0.0
	for _, module := range modules.All() {
		sum += module.Score(text)
	}
	return sum
}
