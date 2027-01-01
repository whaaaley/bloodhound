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

Each number comes from topics that no weight was learned from.

```sh
go run ./bench guess
```
