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
+6.246  posts  examples/rope.txt
     92%  gpt-6.3-astra
      6%  gpt-6.2-sol
      1%  claude-haiku-5-5
      1%  claude-opus-5-5
    ...
```

The first number is the score. Above 0 a text reads like an LLM's, and only about 1 in 100 texts by people gets there. Behind it stands the kind of text, and below it who may have written it, each with how sure bloodhound is.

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

People write docs in another way than stories, so each kind of text has a limit of its own. Bloodhound sees by itself what a text is. To say it yourself, name `docs`, `posts`, `articles`, `papers` or `stories`:

```sh
bloodhound --kind docs README.md
```

To see which words to change, add `--phrases`. It names each worn-out phrase with its line and column:

```
$ echo "The quickest way is a small set of tests." | bloodhound --phrases -
...
-:1:1  the quickest  17 times as often
-:1:21  a small set of  16 times as often
```

Each is a phrase that LLMs use that many times as often as people.

## Background

A bloodhound follows a scent a person can't smell. Every writer leaves one, an LLM too: in its words, its letters and the rhythm of its sentences.

## Usage

`bloodhound help` prints this page, and `bloodhound --help` prints the same.

```
NAME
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
```

## What it does

Bloodhound gives each text a score, and names every model it knows with how sure it is. [Models](docs/models.md) says how often that is right.

What it can't do:

- **Prove anything.** About 1 in 100 texts by people is flagged, and about 5 in 100 by an LLM are not. Never judge a person by a score.
- **Name a model it never read.** It knows thirteen by OpenAI, Anthropic and Google. A text by another goes to whichever writes most like it.
- **Tell close relatives apart.** The maker is right far more often than the model, above all for Claude.
- **Read every language.** It learned from English alone: news, stories, forum posts, abstracts, READMEs and technical docs.
- **See through a rewrite.** Texts that a person or a tool changed afterwards weren't measured, and neither were people who write in a second language.

## How it works

Bloodhound holds no language model. It holds a long list of small signs, each with a weight, and adds up the weights of those it finds.

1. **Clean.** The text gets one plain look: straight quotes, and no badges, tags or link targets.
2. **Look.** Three modules go over it:
   - `grams`: each word and sign, and each pair of neighbors.
   - `letters`: each run of two to four letters.
   - `rhythm`: how long and how uneven the sentences are, how many different words there are, and how often each sign stands.
3. **Add up.** Each sign speaks for an LLM or for a person, a little or a lot. Bloodhound adds them all.
4. **Compare.** From headings, code, quotes, "I", "you" and a few more it sees what kind of text this is. The score is how far the sum lies above the limit of that kind.
5. **Name the model.** A second list says how much each sign speaks for each model. The sums become shares, which together are 100%.

Some signs, as it learned them:

```
Speaks for an LLM    ", and"   ", so"   "its"   "whether"   "I'd"   "still"
Speaks for a person  "..."     "this"   "("     "I think"   "!"     uneven sentences
```

No sign decides alone, and some surprise: a long dash speaks for a person.

**Who set the weights?** People chose the kinds of signs. The weights were learned: a program read thousands of texts whose writer is known, and moved each weight until the two sides came apart. This is logistic regression, an old and simple kind of machine learning.

**Who set the limits?** Other texts by people did. The limit of a kind stands where 1 in 100 of its texts lies above.

[Modules](docs/modules.md) says when a module stays, and [Prior art](docs/prior-art.md) names the papers and projects these ideas came from.

### Worn-out phrases

`--phrases` goes by a list of its own, and doesn't change the score. A program counted every run of one to five words in the texts. A phrase got on the list when at least 8 times as many LLM texts have it, on 10 subjects or more and in more than one kind of text. That left 165.

## Performance

### Texts found

<img src="assets/results-found.svg" width="100%" alt="LLM texts found by bloodhound, slop-lint, prosode-slop, lmscan, proseguard and ZipPy">

Each detector read the same 1,745 texts by LLMs and 1,064 by people. Each got the limit at which 1 in 100 of those people is flagged.
Bloodhound then finds 94.8 of 100 LLM texts.

It learned from none of these texts, but from others by mostly the same models, and these helped decide which of its parts stayed. The other tools never had that help. A blind test, on texts that helped with nothing, comes next and replaces these numbers.

### Kinds of text

At the limits bloodhound comes with, over 2,965 texts by people and 1,745 by LLMs:

| Of 100 | LLM texts found | People flagged | Found, one limit | Flagged, one limit |
| --- | ---: | ---: | ---: | ---: |
| docs | 97.5 | 0.7 | 96.7 | 0.6 |
| posts | 97.1 | 1.3 | 97.1 | 1.2 |
| articles | 85.9 | 1.0 | 91.4 | 2.2 |
| papers | 91.3 | 0.9 | 79.8 | 0.2 |
| stories | 94.5 | 0.8 | 94.5 | 0.8 |
| all of them | 95.5 | 1.0 | 95.1 | 1.0 |

The last two columns show what one limit for every kind would do. Found is better higher, and flagged lower.

### Phrases

The list met the same texts as the kinds above, and was counted from none of them:

| | By LLMs | By people |
| --- | ---: | ---: |
| Phrases named in 1,000 words | 3.15 | 0.41 |
| Of 100 texts, with at least one | 50.6 | 10.6 |

LLMs used 154 of the 165 phrases more often than people there too, and 142 at least twice as often. One phrase proves nothing: about 1 in 10 texts by people has one.

### Models named

<img src="assets/results-model.svg" width="100%" alt="How often bloodhound names each of thirteen models right">

Thirteen models, small and large, each wrote on 76 topics that bloodhound learned nothing from. A blind guess at the model is right 7 times in 100.

| Of 100 texts by | Found | Model named | Maker named |
| --- | ---: | ---: | ---: |
| Claude Haiku 5.5 | 100.0 | 63.2 | 94.7 |
| Claude Sonnet 5.5 | 97.4 | 38.2 | 89.5 |
| Claude Sonnet 5.6 | 88.2 | 27.6 | 72.4 |
| Claude Opus 5.5 | 90.8 | 26.3 | 77.6 |
| Claude Opus 5.6 | 90.8 | 35.5 | 84.2 |
| Claude Fable 5.2 | 88.2 | 42.1 | 82.9 |
| Gemini 4 Hydrogen | 88.2 | 32.9 | 68.4 |
| Gemini 4 Neon | 94.7 | 39.5 | 85.5 |
| Gemini Helium | 96.1 | 48.7 | 80.3 |
| GPT-6 Luna | 98.7 | 76.3 | 90.8 |
| GPT-6.1 Terra | 98.7 | 69.7 | 92.1 |
| GPT-6.2 Sol | 98.7 | 81.6 | 92.1 |
| GPT-6.3 Astra | 88.2 | 81.6 | 85.5 |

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
              Version  Made to                       Found  Ranks right  Names the model  Names phrases
Bloodhound             tell who wrote a text          94.8         99.6  yes              yes
slop-lint     0.10.3   find worn-out phrases           5.9         48.3  no               yes
prosode-slop  0.1.1    find worn-out phrases           3.1         57.0  no               yes
lmscan        0.6.1    tell who wrote a text           0.3         48.2  yes              no
proseguard    0.0.1    find worn-out phrases           0.2         46.1  no               yes
ZipPy         37fe2b2  tell who wrote a text           0.0         36.7  no               no
```

- **Found:** LLM texts flagged, of 100, where 1 in 100 people is flagged too. Higher is better.
- **Ranks right:** of 100 pairs, one text by an LLM and one by a person, how often the LLM's gets the higher score. 50 is a coin toss.

Choose [slop-lint](https://github.com/eric-sabe/slop-lint), [prosode-slop](https://github.com/jordan-gibbs/prosode-slop) or [proseguard](https://github.com/racetozero/proseguard) for rules on style that people wrote by hand. Bloodhound names only phrases it counted.
[lmscan](https://github.com/stef41/lmscan) explains its verdict sign by sign. [ZipPy](https://github.com/thinkst/zippy) is from 2023 and takes other LLM texts to compare with.

## Project structure

```
main.go               entry point
src/
  cli/                the command, its usage page and its exit codes
  clean/              gives every text the same plain look first
  kinds/              what kind of text one is, and the limit of each
  models/             which model wrote it, and how sure that is
  modules/            one algorithm in each folder
    modules.go        the list of those that are on
    grams/            words, signs and neighboring pairs, weighed by who writes them
    letters/          runs of two to four letters, weighed the same way
    rhythm/           how even sentences are, and which signs and endings they use
  phrases/            finds the phrases that LLMs wear out
  read/               goes over a text once, and finds each piece in the weights
bench/
  main.go             measures bloodhound
  all.go              puts every number of a part together
  all_edge.go         runs the other detectors over it
  answers.go          pairs each text with its answer
  guess.go            counts how often the right model was named
  guess_edge.go       prints it
  kinds.go            counts hits and false alarms for each kind of text
  kinds_edge.go       prints it
  load.go             picks the texts of a part
  load_edge.go        reads them and runs bloodhound over them
  look_edge.go        prints the numbers of a part
  move.go             words what a move found
  move_edge.go        holds a new version against the last one
  phrases.go          counts how often each side uses the listed phrases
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
