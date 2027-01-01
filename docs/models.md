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
| claude-fable-5-2 | 69 | 42.0% | 84.1% |
| claude-haiku-5-5 | 69 | 63.8% | 94.2% |
| claude-opus-5-5 | 69 | 27.5% | 78.3% |
| claude-opus-5-6 | 69 | 42.0% | 92.8% |
| claude-sonnet-5-5 | 69 | 40.6% | 91.3% |
| claude-sonnet-5-6 | 69 | 30.4% | 76.8% |
| gemini-4-hydrogen | 69 | 46.4% | 72.5% |
| gemini-4-neon | 69 | 36.2% | 87.0% |
| gemini-helium | 69 | 49.3% | 79.7% |
| gpt-6-luna | 69 | 75.4% | 89.9% |
| gpt-6.1-terra | 69 | 71.0% | 92.8% |
| gpt-6.2-sol | 69 | 84.1% | 97.1% |
| gpt-6.3-astra | 69 | 87.0% | 94.2% |
| every claude | 414 | 41.1% | 86.2% |
| every gemini | 207 | 44.0% | 79.7% |
| every gpt | 276 | 79.3% | 93.5% |
| every model | 897 | 53.5% | 87.0% |
| the same models on tune | 675 | 61.2% | 91.3% |
| people on tune | 1008 | 99.1% | 99.1% |

## How sure it is

Sureness is counted by what bloodhound says, not by who wrote the text: of all answers that say 85%, about 85% should be right. These are the answers of 80% or more:

| Said, 80% sure or more | Texts | How sure | Right |
| --- | ---: | ---: | ---: |
| claude | 20 | 85.1% | 80.0% |
| everything | 1066 | 96.7% | 98.5% |
| gemini | 6 | 81.3% | 66.7% |
| gpt | 93 | 89.6% | 96.8% |
| people | 947 | 97.7% | 99.3% |

Six answers are too few to say how sure Gemini's really are.

The models of one maker write much alike, Claude's most of all. So the maker is the safer answer, and the model is a hint.

```sh
go run ./bench guess
```
