<h1 align="center">bloodhound</h1>

<p align="center">
  <a href="https://github.com/whaaaley/bloodhound/actions/workflows/release.yaml"><img src="https://github.com/whaaaley/bloodhound/actions/workflows/release.yaml/badge.svg" alt="Release"></a>
  <a href="https://pkg.go.dev/github.com/whaaaley/bloodhound"><img src="https://pkg.go.dev/badge/github.com/whaaaley/bloodhound.svg" alt="Go Reference"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/MIT-blue" alt="License: MIT"></a>
</p>

**Tells how much a text reads like an LLM wrote it, and which model it was most likely.**

An answer on a climbing forum, from someone who has been there:

```
Where was the rope in relation to your feet just before you came off? If you're
leading and you've stepped across the rope so it runs down behind your calf, it'll
quite happily take your leg up with it when it comes tight. I've done it once and
the first thing I knew about it was seeing my belayer the wrong way up.

Get someone experienced to watch you climb and point out when you're getting a leg
behind the rope. It's surprisingly hard to spot from above.

If this happened on top rope, I'd also get an instructor to check the fit of your
harness.
```

Nobody has been there. GPT-6.3 Astra wrote it, and bloodhound learned nothing from this text or its topic:

```
$ bloodhound examples/rope.txt
7.755  examples/rope.txt
     92%  gpt-6.3-astra
      7%  gpt-6.2-sol
      1%  people
      0%  claude-haiku-5-5
    ...
```

The first number is the score. Above 3.591 a text reads like an LLM's, and only about 1 in 100 texts by people gets there. Below it stands who may have written the text, each with how sure bloodhound is.

It takes about 3 milliseconds, on your own computer. No model is asked, and no text is sent anywhere.

## Quick start

### Install

With [Go](https://go.dev/dl/) 1.27 or later, run:

```sh
go install github.com/whaaaley/bloodhound@latest
bloodhound --version
```

If the second line says `command not found`, add Go's bin folder, usually `~/go/bin`, to your `PATH`.

### First run

Name any text, or pipe one in:

```sh
bloodhound README.md
pbpaste | bloodhound -
```

For a program or an agent, `--json` prints the same as a list, and many files at once are read side by side:

```sh
bloodhound --json docs/*.md
```

## Background

A bloodhound follows a scent a person can't smell. Every writer leaves one, an LLM too: in its words, its letters and the rhythm of its sentences.

## Usage

`bloodhound help` prints this page, and `bloodhound --help` prints the same.

```
NAME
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
```

## What it does

Bloodhound gives each text a score, and names every model it knows with how sure it is. [Models](docs/models.md) says how often that is right.

What it can't do:

- **Prove anything.** About 1 in 100 texts by people is flagged, and about 8 in 100 by an LLM are not. Never judge a person by a score.
- **Name a model it never read.** It knows thirteen by OpenAI, Anthropic and Google. A text by another goes to whichever writes most like it.
- **Tell close relatives apart.** The maker is right far more often than the model, above all for Claude.
- **Read every language.** It learned from English alone: news, stories, answers, questions, abstracts and READMEs.
- **See through a rewrite.** Texts that a person or a tool changed afterwards weren't measured, and neither were people who write in a second language.

## How it works

Bloodhound holds no language model. It holds a long list of small signs, each with a weight, and adds up the weights of those it finds.

1. **Clean.** The text gets one plain look: straight quotes, and no badges, tags or link targets.
2. **Look.** Three modules go over it:
   - `grams`: each word and sign, and each pair of neighbors.
   - `letters`: each run of two to four letters.
   - `rhythm`: how long and how uneven the sentences are, how many different words there are, and how often each sign stands.
3. **Add up.** Each sign speaks for an LLM or for a person, a little or a lot. The sum is the score.
4. **Name the model.** A second list says how much each sign speaks for each model. The sums become shares, which together are 100%.

Some signs, as it learned them:

```
Speaks for an LLM    ", and"   ", so"   "its"   "whether"   "I'd"   "still"
Speaks for a person  "..."     "this"   "("     "I think"   "!"     uneven sentences
```

No sign decides alone, and some surprise: a long dash speaks for a person.

**Who set the weights?** People chose the kinds of signs. The weights were learned: a program read thousands of texts whose writer is known, and moved each weight until the two sides came apart. This is logistic regression, an old and simple kind of machine learning.

**Who set the limit?** Other texts by people did. It stands where 1 in 100 of them lies above.

[Modules](docs/modules.md) says when a module stays, and [Prior art](docs/prior-art.md) names the papers and projects these ideas came from.

## Performance

### Texts found

<img src="assets/results-found.svg" width="100%" alt="LLM texts found by bloodhound, slop-lint, prosode-slop, lmscan, proseguard and ZipPy">

Each detector read the same 1,580 texts by LLMs and 1,008 by people. Each got the limit at which 1 in 100 of those people is flagged.
Bloodhound then finds 94.6 of 100 LLM texts. At its own limit, set on other texts, it finds 92.0, and flags 0.7 of 100 people.

It learned from none of these texts, but from others by mostly the same models, and these helped decide which of its parts stayed. The other tools never had that help. A blind test, on texts that helped with nothing, comes next and replaces these numbers.

### Models named

<img src="assets/results-model.svg" width="100%" alt="How often bloodhound names each of thirteen models right">

Thirteen models, small and large, each wrote on 69 topics that bloodhound learned nothing from. A blind guess at the model is right 7 times in 100.

| Of 100 texts by | Found | Model named | Maker named |
| --- | ---: | ---: | ---: |
| Claude Haiku 5.5 | 100.0 | 63.8 | 94.2 |
| Claude Sonnet 5.5 | 98.6 | 40.6 | 91.3 |
| Claude Sonnet 5.6 | 88.4 | 30.4 | 76.8 |
| Claude Opus 5.5 | 91.3 | 27.5 | 78.3 |
| Claude Opus 5.6 | 98.6 | 42.0 | 92.8 |
| Claude Fable 5.2 | 88.4 | 42.0 | 84.1 |
| Gemini 4 Hydrogen | 85.5 | 46.4 | 72.5 |
| Gemini 4 Neon | 92.8 | 36.2 | 87.0 |
| Gemini Helium | 91.3 | 49.3 | 79.7 |
| GPT-6 Luna | 98.6 | 75.4 | 89.9 |
| GPT-6.1 Terra | 98.6 | 71.0 | 92.8 |
| GPT-6.2 Sol | 100.0 | 84.1 | 97.1 |
| GPT-6.3 Astra | 92.8 | 87.0 | 94.2 |

Found counts at the limit where 1 in 100 people is flagged. Higher is better in every column. [Models](docs/models.md) says how sure the answers are.

### Time

<img src="assets/results-time.svg" width="100%" alt="Time of bloodhound, proseguard, prosode-slop, slop-lint, lmscan and ZipPy to check 672 words">

The median is 3.0 ms for bloodhound and 5.0 for proseguard, the next one. On a PC with 12 processors, one call reads 3,212 texts in 0.3 s.

`scripts/bench` runs each tool's own command 40 times on one text with [hyperfine](https://github.com/sharkdp/hyperfine). With the six installed, give it a folder for the results and a text:

```sh
scripts/bench /tmp README.md
```

### Memory

<img src="assets/results-memory.svg" width="100%" alt="Peak memory of bloodhound, proseguard, prosode-slop, slop-lint, lmscan and ZipPy">

Memory is the peak of one run, by GNU time: 10.3 MiB for bloodhound, and 4.0 for proseguard, which needs the least.

Time and memory were measured on January 1, 2027, on a quiet MacBook with an M2, without the network.

### Size

<img src="assets/results-size.svg" width="100%" alt="Lines of code of bloodhound and five other detectors">

The chart counts the code of each program, without tests, blanks, comments, libraries, and what it was made or measured with. Bloodhound's weights aren't code and aren't counted.
[Stave](https://github.com/whaaaley/stave) draws every chart from `charts.json`.

### The texts

They stay private: many belong to other people, and a detector can't learn by heart what nobody can read. People wrote theirs in 2021 or before, ahead of ChatGPT.
[Texts](docs/texts.md) says which there are, and [The yardstick](docs/yardstick.md) how they measure. Both programs are in `bench/`, ready for texts of your own.

## Compared with others

All of these run on your computer and ask no model:

```
              Version  Made to                       Found  Ranks right  Names the model
Bloodhound             tell who wrote a text          94.6         99.6  yes
slop-lint     0.10.3   find worn-out phrases           6.5         48.2  no
prosode-slop  0.1.1    find worn-out phrases           3.2         57.6  no
lmscan        0.6.1    tell who wrote a text           0.3         49.1  yes
proseguard    0.0.1    find worn-out phrases           0.3         46.4  no
ZipPy         37fe2b2  tell who wrote a text           0.0         36.0  no
```

- **Found:** LLM texts flagged, of 100, where 1 in 100 people is flagged too. Higher is better.
- **Ranks right:** of 100 pairs, one text by an LLM and one by a person, how often the LLM's gets the higher score. 50 is a coin toss.

Choose [slop-lint](https://github.com/eric-sabe/slop-lint), [prosode-slop](https://github.com/jordan-gibbs/prosode-slop) or [proseguard](https://github.com/racetozero/proseguard) to see which phrases to change. They point at the line, and bloodhound doesn't.
[lmscan](https://github.com/stef41/lmscan) explains its verdict sign by sign. [ZipPy](https://github.com/thinkst/zippy) is from 2023 and takes other LLM texts to compare with.

## Project structure

```
main.go               entry point
src/
  cli/                the command, its usage page and its exit codes
  clean/              gives every text the same plain look first
  models/             which model wrote it, and how sure that is
  modules/            one algorithm in each folder
    modules.go        the list of those that are on
    grams/            words, signs and neighboring pairs, weighed by who writes them
    letters/          runs of two to four letters, weighed the same way
    rhythm/           how even sentences are, and which signs and endings they use
  read/               goes over a text once, and finds each piece in the weights
bench/
  main.go             measures bloodhound
  answers.go          pairs each text with its answer
  guess.go            counts how often the right model was named
  guess_edge.go       prints it
  load.go             picks the texts of a part
  load_edge.go        reads them and runs bloodhound over them
  look_edge.go        prints the numbers of a part
  move.go             words what a move found
  move_edge.go        holds a new version against the last one
  outside_edge.go     measures a detector that isn't ours
  table.go            lays the numbers out
  tools_edge.go       starts each version
  guess_test.go       tests the count
  main_test.go        tests the rest
  learn/              finds the weights of a module in the build texts
  list/               reads the list of texts
  score/              gives many texts their score at once
  texts/              checks the texts that bloodhound is measured on
  yard/               holds an old version against a new one
docs/
  models.md           how a model is named, and how often that is right
  modules.md          what a module is, and when it stays
  prior-art.md        the papers and projects its ideas came from
  texts.md            which texts there are, and what the check refuses
  yardstick.md        how a new version is measured against the last
examples/             the text at the top
AGENTS.md             links to this README, for coding agents
CLAUDE.md             links to this README, for Claude Code
.canon/               bloodhound's rules, checked by canon
.canon-shared/        the canon rules shared word for word with the sibling projects
.hooks/               the maintainer's Git hooks
.parity/              which files bloodhound keeps in step with its sibling projects
.gitattributes        checks every text file out with LF line endings, on every platform
charts.json           the numbers behind each chart, from which stave draws it
assets/
  results-found.svg   the chart of texts found
  results-model.svg   the chart of models named
  results-time.svg    the time chart
  results-memory.svg  the memory chart
  results-size.svg    the lines-of-code chart
scripts/
  check               runs the lint, test and rule checks
  bench               times bloodhound against five other detectors
  texts               starts bench/texts
.github/workflows/    the checks, and the release of main after them
```

## Testing instructions

Run each check from the repository's root:

```sh
scripts/check lint       # gofmt, go vet on each system, exhaustive, dogtag and the charts
scripts/check test       # go test ./...
scripts/check cov        # go test -cover ./..., each package's share
scripts/check decisions  # canon's rules in .canon/
scripts/check github     # the page on GitHub, with gh
```

When `lint` names a chart, it no longer shows what `charts.json` says or how many lines the files have: `go run github.com/whaaaley/stave@v0.1.3 count` draws it again.

## Releases

Each push to `main` runs `.github/workflows/release.yaml`, which releases bloodhound with [cadence](https://github.com/whaaaley/cadence) once the checks pass.

## Code style

Bloodhound is written in Go with its standard library alone. Files that end in `_edge.go` reach outside the program, and no other does.

## Unsupported

These were left out on purpose:

- **Asking a model.** The same text has to give the same score, on any computer, without the network.
- **Saying who wrote a text.** A score can be wrong, and a person can write like an LLM.

## Common issues

### The file isn't found

```
bloodhound: open letter.md: no such file or directory
```

**Why:** The path counts from the folder you are in.

**Fix:** Name the file from there, or its full path.

## License

Bloodhound is released under the [MIT license](LICENSE).
