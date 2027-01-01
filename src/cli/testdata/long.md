# Texts

Bloodhound is measured on texts whose writer is known. The texts belong to others, so they stay on the maintainer's computer and never enter the repository.

```sh
scripts/texts check
```

It prints how many texts each part holds. For a set that gives its sides away, it prints a line for each reason and exits with 1.

## Where they are

```
~/.local/share/bloodhound/
  texts.tsv     the list, one line for each text
  texts/        the texts of build and tune
~/.local/share/bloodhound-sealed/
                the texts of the sealed part
~/.local/share/bloodhound-final/
                the texts of the final part
```

`scripts/texts --list <path> check` reads another list, with the folders beside it named in the same way.

## The four parts

- **build:** what a module learns from.
- **tune:** what decides whether a module stays.
- **sealed:** what nobody reads. It is counted every fifth round, and takes out what was learned by heart.
- **final:** what is counted once, at the very end.

The sealed and the final part each have one model and one kind of text that stand nowhere else.

## The list

Tabs stand between the columns, and the first line names them.

| Column | What it says |
| --- | --- |
| `file` | the path inside the folder of its part |
| `part` | `build`, `tune`, `sealed` or `final` |
| `side` | `people` or `llm` |
| `source` | the author, project or page the people's text came from |
| `topic` | what it is about, the same for a text and its counterparts |
| `kind` | such as `news`, `readme` or `story` |
| `model` | the model, and `-` for people |
| `year` | when it was written |
| `license` | what its set allows |
| `words` | how many words it has |
| `sha256` | the checksum of the file |

## What the check refuses

- A source or a topic that stands in two parts, since a module could know it already.
- A text by an LLM without one by people on the same topic in its part.
- A text by people from 2022 or later, since a model could have written it.

A file or a part is refused too:

- A file that is missing, changed or there twice.
- A kind that only one side of a part has, or that one side has far more of.
- A sealed or final part without a model and a kind of its own.
- A part with fewer than 1,000 texts by people or 300 by LLMs.

### When two sides differ

Nothing but the writer may tell the two sides of a part apart, nor those of one kind in it. A mark is something one can count without reading, such as the length or a part of the format.

For each mark, the check looks for the limit that parts the two sides best. With none, people and LLMs would stand on both sides of it in the same shares. The check refuses a mark whose shares differ by more than 10 points and what chance gives for that many texts.

The marks are:

- the number of words, and of numbers in them
- headings, list lines, quoted lines, tables and formulas
- bold, italics, code and links
- paragraphs and wrapped lines
- British spellings
- spaces before a comma or period, and doubled spaces
- curly quotes and double dashes
- an end without a period

`scripts/texts counts` prints each mark of each kind in each part, with how far the sides stand apart and how far they may. It shows no text, so it's the way to look at the sealed and the final part.

### What counts as the writer

A mark is what the request or the collection decides: how long a text is, how it's laid out, and how many facts its writer was given. What a writer picks sentence by sentence is no mark, such as words, parentheses, dashes inside a sentence or questions. That is what bloodhound has to find.
# The yardstick

The yardstick says whether a module stays. It runs old against new, on the texts that [Texts](texts.md) describes, and a module that cheats loses on it.

```sh
go run ./bench move <module>  # one module, with it against without it
go run ./bench now            # bloodhound as it is, on tune
go run ./bench suite          # the thirteen models, on topics never learned from
go run ./bench guess          # which model wrote it, on topics never learned from
go run ./bench ask            # the texts as JSON, for another detector
go run ./bench outside <file> # that detector's numbers, from its scores
go run ./bench sealed         # the sealed part, totals alone
go run ./bench final          # the final part, once
```

Each `move` adds a line to `~/.local/share/bloodhound/rounds.tsv`, and each look at the sealed or final part one to `calls.tsv` beside it.

## The limit

A text is flagged when its score is above the limit. The limit is the lowest one at which no more than 1 in 100 people's texts is flagged.

It comes from one half of build, split by source. Modules learn from the other half, since a module knows the texts it learned from too well to set a limit on them.

## The numbers

- **Hit rate:** how many of 100 LLM texts are flagged. Higher is better.
- **False alarms:** how many of 100 people's texts are flagged. Lower is better, and about 1 is expected.

With each comes its range:

- **Range:** where the number lies in 95 of 100 draws. Whole sources are drawn, in tune and in the half that sets the limit, since texts by one author are alike.

To hold detectors beside each other, the hit rate is also given at the limit where the people of that part have exactly 1% false alarms.

Each is given for all texts and by length: under 150 words, 150 to 299, and 300 or more.

`go run ./bench guess` measures the list of models instead: how often its first guess is right, its maker is, and what it is 80% sure of. [Models](models.md#how-often-it-is-right) has the numbers.

## When a module stays

Each move is measured on tune and on the suite's fifth of topics that nothing learned from, all together. These have to hold:

- The hit rate rises, and the range of the gain lies above 0.
- It rises too at the limit where the people of tune have 1% false alarms.
- The false alarms on tune are not above 1% beyond chance.
- It finds no less, beyond chance, in tune or in the suite alone.

The second and third keep a module from winning by flagging more of everyone.
# Modules

A module is one algorithm. It has a folder of its own in `src/modules/`, reads the whole text, and never looks at another module.

```go
type Module interface {
	Name() string
	Score(text string) float64
}
```

The score is higher the more a text reads like an LLM's, and 0 where the module can't tell.

## When it stays

A module stays when the whole finds more LLM texts with it than without it, while 1 in 100 texts by people is flagged. The gain has to be larger than chance.

One that doesn't is taken out again, and its numbers are kept.
# Models

Bloodhound names every model it knows with how sure it is, people among them. The surest stands first, and all together are 100%. None is ever surer than 99%.

```
4.812  letter.md
    52%  claude-opus-5-6
    21%  claude-sonnet-5-6
    ...
     1%  people
```

An empty text gets no list. `--json` prints the same as a list for programs, one entry for each file:

```json
[{"file":"letter.md","score":4.812,"models":[{"model":"claude-opus-5-6","sure":0.52}]}]
```

## How it gets there

1. The score says how sure it is that an LLM wrote the text at all. What is left belongs to people.
2. The rest is split over the models, by the words, the signs, the pairs and the runs of letters each of them uses more than the others.

The list knows only the models it learned from. A text by any other one is given to those that write most like it.

## How often it is right

Thirteen models each wrote on the same 320 topics. A fifth of the topics is kept from all learning, and measures. With thirteen models and people, a blind guess would be right about 7 times in 100.

| Written by | Texts | First guess right | Maker right |
| --- | ---: | ---: | ---: |
| all thirteen models | 897 | 53.5% | 87.1% |
| Claude, six models | 414 | 41.1% | 87.0% |
| Gemini, three models | 207 | 44.4% | 78.7% |
| GPT, four models | 276 | 79.0% | 93.5% |
| people, other topics | 1,008 | 99.1% | 99.1% |

Sureness is counted by what bloodhound says, not by who wrote the text: of all answers that say 85%, about 85% should be right. These are the answers of 80% or more:

| It says | Texts | How sure | Right |
| --- | ---: | ---: | ---: |
| Claude | 20 | 85.1% | 80.0% |
| Gemini | 6 | 81.3% | 66.7% |
| GPT | 93 | 89.6% | 96.8% |
| people | 947 | 97.7% | 99.3% |

Six answers are too few to say how sure Gemini's really are.

The models of one maker write much alike, Claude's most of all. So the maker is the safer answer, and the model is a hint.

```sh
go run ./bench guess
```
