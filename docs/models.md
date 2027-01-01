# Models

Bloodhound names every model it knows with how sure it is, people among them. The surest stands first, and all together are 100%. None is ever surer than 99%.

```
+4.812  posts  letter.md
    52%  claude-opus-5-6
    21%  claude-sonnet-5-6
    ...
     1%  people
```

An empty text gets no list. `--json` prints the same as a list for programs, one entry for each file:

```json
[{"file":"letter.md","kind":"posts","score":4.812,"models":[{"model":"claude-opus-5-6","sure":0.52}]}]
```

## How it gets there

1. The score says how sure it is that an LLM wrote the text at all. What is left belongs to people.
2. The rest is split over the models, by the words, the signs, the pairs and the runs of letters each of them uses more than the others.

The list knows only the models it learned from. A text by any other one is given to those that write most like it.

## How often it is right

Thirteen models each wrote on the same 360 topics. A fifth of the topics is kept from all learning, and measures. With thirteen models and people, a blind guess would be right about 7 times in 100.

| Written by | Texts | First guess right | Maker right |
| --- | ---: | ---: | ---: |
| claude-fable-5-2 | 76 | 42.1% | 82.9% |
| claude-haiku-5-5 | 76 | 63.2% | 94.7% |
| claude-opus-5-5 | 76 | 26.3% | 77.6% |
| claude-opus-5-6 | 76 | 35.5% | 84.2% |
| claude-sonnet-5-5 | 76 | 38.2% | 89.5% |
| claude-sonnet-5-6 | 76 | 27.6% | 72.4% |
| gemini-4-hydrogen | 76 | 32.9% | 68.4% |
| gemini-4-neon | 76 | 39.5% | 85.5% |
| gemini-helium | 76 | 48.7% | 80.3% |
| gpt-6-luna | 76 | 76.3% | 90.8% |
| gpt-6.1-terra | 76 | 69.7% | 92.1% |
| gpt-6.2-sol | 76 | 81.6% | 92.1% |
| gpt-6.3-astra | 76 | 81.6% | 85.5% |
| every claude | 456 | 38.8% | 83.6% |
| every gemini | 228 | 40.4% | 78.1% |
| every gpt | 304 | 77.3% | 90.1% |
| every model | 988 | 51.0% | 84.3% |
| the same models on tune | 749 | 56.5% | 89.7% |
| people on tune | 1064 | 99.5% | 99.5% |

## How sure it is

Sureness is counted by what bloodhound says, not by who wrote the text: of all answers that say 85%, about 85% should be right. These are the answers of 80% or more:

| Said, 80% sure or more | Texts | How sure | Right |
| --- | ---: | ---: | ---: |
| claude | 23 | 83.5% | 82.6% |
| everything | 1163 | 97.0% | 97.6% |
| gemini | 4 | 85.0% | 75.0% |
| gpt | 85 | 89.8% | 97.6% |
| people | 1051 | 98.0% | 98.0% |

Four answers are too few to say how sure Gemini's really are.

The models of one maker write much alike, Claude's most of all. So the maker is the safer answer, and the model is a hint.

```sh
go run ./bench guess
```
