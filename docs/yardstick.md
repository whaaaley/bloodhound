# The yardstick

The yardstick says whether a module stays. It runs old against new, on the texts that [Texts](texts.md) describes, and a tool that cheats loses on it.

```sh
go run ./bench move <module>  # one module, with it against without it
go run ./bench now            # both tools as they are, on tune
go run ./bench ask            # the texts as JSON, for another detector
go run ./bench outside <file> # that detector's numbers, from its scores
go run ./bench pairs          # 30 texts of tune before and after recant
go run ./bench sealed         # the sealed part, totals alone
go run ./bench final          # the final part, once
```

Each `move` adds a line to `~/.local/share/cant/rounds.tsv`, and each look at the sealed or final part one to `calls.tsv` beside it.

## The limit

A text is flagged when its score is above the limit. The limit is the lowest one at which no more than 1 in 100 people's texts is flagged.

It comes from one half of build, split by source. Modules learn from the other half, since a module knows the texts it learned from too well to set a limit on them.

## The numbers

- **Hit rate:** how many of 100 AI texts are flagged. Higher is better.
- **False alarms:** how many of 100 people's texts are flagged. Lower is better, and about 1 is expected.

With each comes its range:

- **Range:** where the number lies in 95 of 100 draws. Whole sources are drawn, in tune and in the half that sets the limit, since texts by one author are alike.

To hold detectors beside each other, the hit rate is also given at the limit where the people of that part have exactly 1% false alarms.

Each is given for all texts and by length: under 150 words, 150 to 299, and 300 or more.

## When a module of cant stays

- The hit rate rises on AI texts or on what recant made of them, and the range of the gain lies above 0.
- It falls on neither: no range lies below 0.

Two more things keep a module from winning by flagging more of everyone:

- The hit rate rises too at the limit where tune itself has 1% false alarms.
- The false alarms on tune are not above 1% beyond chance.

## When a module of recant stays

Fewer AI texts are flagged after it, and the range of the drop lies above 0. Then every single text is compared with its original. One fault is enough to lose:

- A number, name, link, quote, code block or word such as "not" is gone, new, changed or in another place.
- The length changed by more than 10%.

A change of meaning or a trick counts too:

- Words that stayed stand in another order, since the order says who did what.
- A sentence has no counterpart.
- A letter or sign came in that the original doesn't have and a keyboard doesn't either, such as a lookalike or an invisible one.

People's texts have to stay nearly as they were: at most 2 words in 100 may differ over all of them.

### What no rule sees

A word can be exchanged for its opposite, such as "rose" for "fell", and every rule above still holds. 

So every fifth round a reader gets 30 texts before and after, without the scores, and says for each whether both say the same. A module that changed one goes.

The reader sees the same texts until all are approved, and then the next 30. A text that recant writes in another way later is read again. Their order hangs on a seed in `read.tsv`, beside the list of texts, which stands in no code.
