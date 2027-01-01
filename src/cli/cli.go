// Package cli runs bloodhound's commands, and alone prints and picks exit codes.
package cli

import (
	"encoding/json"
	"fmt"
	"io"
)

const page = `NAME
    bloodhound - measures how much a text reads like an LLM wrote it

SYNOPSIS
    bloodhound [--json] <file>...
    bloodhound [--json] -
    bloodhound --version
    bloodhound help

DESCRIPTION
    Each file gets its score, higher for an LLM's text, and its name.
    Below stands every model, people among them, with how sure
    bloodhound is that it wrote the text. Together they are 100%.

    A - reads standard input. No model is asked, no text leaves the
    computer, and the same text gives the same answer.

OPTIONS
    --json
        Print a list for programs: file, score, and the models, each
        with how sure it is from 0 to 1.

    --version, -v
        Print the version bloodhound was built at, such as v0.1.4, or
        (devel) for a build outside a release.

    help, --help
        Print this page.

EXIT STATUS
    0    every text was measured
    2    a file could not be read, for the reason on stderr
`

// Run answers one call of bloodhound.
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	stop := func(reason, next string) int {
		fmt.Fprintf(stderr, "bloodhound: %s\nnext: %s\n", reason, next)
		return 2
	}
	if len(args) == 1 && (args[0] == "help" || args[0] == "--help") {
		fmt.Fprint(stdout, page)
		return 0
	}
	if len(args) == 1 && (args[0] == "--version" || args[0] == "-v") {
		fmt.Fprintln(stdout, "bloodhound", version())
		return 0
	}
	list := len(args) > 0 && args[0] == "--json"
	if list {
		args = args[1:]
	}
	if len(args) == 0 {
		return stop("no file named", "run bloodhound <file>, or bloodhound help for the full usage")
	}
	answers := make([]answer, len(args))
	for i, name := range args {
		text, err := open(name, stdin)
		if err != nil {
			return stop(err.Error(), "name a file that can be read")
		}
		answers[i] = ask(name, text)
		if !list {
			fmt.Fprint(stdout, answers[i])
		}
	}
	if list {
		if err := json.NewEncoder(stdout).Encode(answers); err != nil {
			return stop(err.Error(), "see whether what reads the list is still open")
		}
	}
	return 0
}
