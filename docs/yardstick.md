# The yardstick

The yardstick says whether a module stays. It runs old against new, on the texts that [Texts](texts.md) describes, and a module that cheats loses on it.

```sh
go run ./bench move <module>   # one module, with it against without it
go run ./bench now             # bloodhound as it is, on tune
go run ./bench suite           # the thirteen models, on topics never learned from
go run ./bench kinds           # each kind of text, by its own limit and by one for all
go run ./bench phrases         # how often LLMs and people use the listed phrases
go run ./bench guess           # which model wrote it, on topics never learned from
go run ./bench all <program>   # every number at once, with other detectors beside
go run ./bench sealed          # the sealed part, totals alone
go run ./bench final <program> # the same as all, on the final part, once
```

Each `move` adds a line to `~/.local/share/bloodhound/rounds.tsv`, and each look at the sealed or final part one to `calls.tsv` beside it.

The `<program>` runs the other detectors. It reads a JSON list of texts, and prints one list of scores for each detector, higher for an LLM:

```json
{"slop-lint": [0.4, 0], "ZipPy": [-0.2, 0.1]}
```

## The limit

A text is flagged when its score is above the limit. The limit is the lowest one at which no more than 1 in 100 people's texts is flagged.

The yardstick sets a limit anew for each version, so that two can be compared. What bloodhound itself goes by stands in `src/kinds/weights.tsv`, one for each kind.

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
