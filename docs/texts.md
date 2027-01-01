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
  suite/        what each of thirteen models wrote on the same topics
  limits/       more texts by people, in a folder for each kind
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

### More texts by people

Each text in `limits/` has one role, and no part of the list holds its source:

- A third teaches the modules what people write in each kind.
- A third sets the limit of each kind, with the half of build that no module learned from.
- A third only measures, in `go run ./bench kinds`.

All pages of one project and all reports of one writer have the same role.

### What stands nowhere else

The sealed and the final part each have one model and one kind of text that the other parts of the list lack.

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
