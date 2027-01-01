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

1. The score says how sure it is that an AI wrote the text at all. What is left belongs to people.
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
