# Models

Bloodhound names every model it knows with how sure it is, people among them. The surest stands first, and all together are 100%.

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

| Texts | Count | First guess right | Maker right | Right when 80% sure or more |
| --- | ---: | ---: | ---: | ---: |
| all thirteen models | 897 | 52.6% | 86.1% | 86.8% of 129 |
| Claude, six models | 414 | 39.9% | 85.3% | 69.6% of 23 |
| Gemini, three models | 207 | 43.0% | 77.8% | 41.7% of 12 |
| GPT, four models | 276 | 79.0% | 93.5% | 96.8% of 94 |
| people, other topics | 1,008 | 99.0% | 99.0% | 100.0% of 948 |

The models of one maker write much alike, Claude's most of all. So the maker is the safer answer, and the model is a hint.

```sh
go run ./bench guess
```
