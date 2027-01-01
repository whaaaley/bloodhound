// Package cli runs bloodhound's commands, and alone prints and picks exit codes.
package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"slices"

	"github.com/whaaaley/bloodhound/src/kinds"
)

const page = `NAME
    bloodhound - measures how much a text reads like an LLM wrote it

SYNOPSIS
    bloodhound [--json] [--phrases] [--kind <kind>] <file>...
    bloodhound [--json] [--phrases] [--kind <kind>] -
    bloodhound --version
    bloodhound help

DESCRIPTION
    Each file gets its score, its kind and its name. Above 0 a text
    reads like an LLM's, and about 1 in 100 texts by people gets there.
    Below stands every model, people among them, with how sure
    bloodhound is that it wrote the text. Together they are 100%.

    A - reads standard input. No model is asked, no text leaves the
    computer, and the same text gives the same answer.

OPTIONS
    --json
        Print a list for programs: file, kind, score, and the models,
        each with how sure it is from 0 to 1.

    --kind docs|posts|articles|papers|stories
        Measure the files as this kind of text. People write docs in
        another way than stories, so each kind has a limit of its own.
        Without it, bloodhound goes by what each text looks like.

    --phrases
        Name each worn-out phrase with its line and column, and how many
        times as often LLMs use it as people do. Code is passed over.
        With --json, each text has a list of them.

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
	list, how := false, asked{}
	for len(args) > 0 && (args[0] == "--json" || args[0] == "--phrases" || args[0] == "--kind") {
		if args[0] != "--kind" {
			list, how.phrases = list || args[0] == "--json", how.phrases || args[0] == "--phrases"
			args = args[1:]
			continue
		}
		const names = "name docs, posts, articles, papers or stories"
		if len(args) == 1 {
			return stop("--kind needs a name", names)
		}
		if how.kind = args[1]; !slices.Contains(kinds.Names, how.kind) {
			return stop("no kind is called "+how.kind, names)
		}
		args = args[2:]
	}
	if len(args) == 0 {
		return stop("no file named", "run bloodhound <file>, or bloodhound help for the full usage")
	}
	answers, err := askAll(args, how, stdin)
	if !list {
		for _, a := range answers {
			fmt.Fprint(stdout, a)
		}
	}
	if err != nil {
		return stop(err.Error(), "name a file that can be read")
	}
	if list {
		if err := json.NewEncoder(stdout).Encode(answers); err != nil {
			return stop(err.Error(), "see whether what reads the list is still open")
		}
	}
	return 0
}
