# bloodhound

**Measures how much a text reads like an AI wrote it.**

Bloodhound gives each text one score, and names the models that may have written it, each with how sure it is. It asks no model, sends no text anywhere, and gives the same text the same answer.

## Quick start

### Install

This repository is private. With [Go](https://go.dev/dl/) 1.27 or later, run this in a clone of it:

```sh
go install .
bloodhound --version
```

### First run

```sh
bloodhound README.md
```

## Background

A bloodhound follows a scent a person can't smell. Every writer leaves one, an AI too: in its words, its letters and the rhythm of its sentences.

## Usage

`bloodhound help` prints this page, and `bloodhound --help` prints the same.

```
NAME
    bloodhound - measures how much a text reads like an AI wrote it

SYNOPSIS
    bloodhound [--json] <file>...
    bloodhound [--json] -
    bloodhound --version
    bloodhound help

DESCRIPTION
    Each file gets its score, higher for an AI's text, and its name.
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
```

## What it does

Bloodhound first gives a text one plain look: straight quotes, and no badges, tags or link targets. Then it runs each module that is on over the whole text, and adds up what they say. [Modules](docs/modules.md) says what a module is, and when it stays.

It then names every model it knows, with how sure it is. [Models](docs/models.md) says how it gets there.

A score is no proof of who wrote a text. It says how much the text reads like the AI texts that bloodhound was measured on.

## Performance

Bloodhound is still being built, and its numbers change from round to round. [Texts](docs/texts.md) says what it is measured on, and [The yardstick](docs/yardstick.md) how.

## Compared with others

Other detectors read the same texts, each hit rate beside its false alarms. The numbers come with the first release that has all its modules.

## Project structure

```
main.go              entry point
src/
  cli/               the command, its usage page and its exit codes
  clean/             gives every text the same plain look first
  models/            which model wrote it, and how sure that is
  modules/           one algorithm in each folder
    modules.go       the list of those that are on
    grams/           words, signs and neighboring pairs, weighed by who writes them
    letters/         runs of two to four letters, weighed the same way
    rhythm/          how even sentences are, and which signs and endings they use
  tally/             weighs the pieces of a text by who writes them
bench/
  main.go            measures bloodhound
  answers.go         pairs each text with its answer
  guess.go           counts how often the right model was named
  guess_edge.go      prints it
  load.go            picks the texts of a part
  load_edge.go       reads them and runs bloodhound over them
  look_edge.go       prints the numbers of a part
  move.go            words what a move found
  move_edge.go       holds a new version against the last one
  outside_edge.go    measures a detector that isn't ours
  table.go           lays the numbers out
  tools_edge.go      starts each version
  guess_test.go      tests the count
  main_test.go       tests the rest
  learn/             finds the weights of a module in the build texts
  list/              reads the list of texts
  score/             gives many texts their score at once
  texts/             checks the texts that bloodhound is measured on
  yard/              holds an old version against a new one
docs/
  modules.md         what a module is, and when it stays
  texts.md           which texts there are, and what the check refuses
  yardstick.md       how a new version is measured against the last
AGENTS.md            links to this README, for coding agents
CLAUDE.md            links to this README, for Claude Code
.canon/              bloodhound's rules, checked by canon
.canon-shared/       the canon rules shared word for word with the sibling projects
.hooks/              the maintainer's Git hooks
.parity/             which files bloodhound keeps in step with its sibling projects
.gitattributes       checks every text file out with LF line endings, on every platform
scripts/
  check              runs the lint, test and rule checks
  texts              starts bench/texts
.github/workflows/   the checks, and the release of main after them
```

## Testing instructions

Run each check from the repository's root:

```sh
scripts/check lint       # gofmt, go vet on each system, exhaustive and dogtag
scripts/check test       # go test ./...
scripts/check cov        # go test -cover ./..., each package's share
scripts/check decisions  # canon's rules in .canon/
```

## Releases

Each push to `main` runs `.github/workflows/release.yaml`, which releases bloodhound with [cadence](https://github.com/whaaaley/cadence) once the checks pass.

## Code style

Bloodhound is written in Go with its standard library alone. Files that end in `_edge.go` reach outside the program, and no other does.

## Unsupported

These were left out on purpose:

- **Asking a model.** The same text has to give the same score, on any computer, without the network.
- **Saying who wrote a text.** A score can be wrong, and a person can write like an AI.

## Common issues

### The file isn't found

```
bloodhound: open letter.md: no such file or directory
```

**Why:** The path counts from the folder you are in.

**Fix:** Name the file from there, or its full path.

## License

This repository is private, and nobody else gets the code.
