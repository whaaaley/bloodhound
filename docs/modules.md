# Modules

A module is one algorithm. It has a folder of its own in `src/modules/`, reads the whole text, and never looks at another module.

```go
type Module interface {
	Name() string
	Score(text read.Text) float64
}
```

The score is higher the more a text reads like an LLM's, and 0 where the module can't tell.

## When it stays

A module stays when the whole finds more LLM texts with it than without it, while 1 in 100 texts by people is flagged. The gain has to be larger than chance.

One that doesn't is taken out again, and its numbers are kept.
