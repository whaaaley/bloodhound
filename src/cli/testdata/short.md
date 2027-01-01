# Modules

A module is one algorithm. It has a folder of its own in `src/modules/`, reads the whole text, and never looks at another module.

```go
type Module interface {
	Name() string
	Score(text string) float64
}
