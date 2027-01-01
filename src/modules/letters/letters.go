// Package letters scores the runs of two to four letters in a text, by how much likelier LLMs or people write them.
package letters

import "github.com/whaaaley/bloodhound/src/read"

// Module has its weights from go run ./bench/learn.
type Module struct{}

func (Module) Name() string { return "letters" }

func (Module) Score(text read.Text) float64 { return text.Runs.LLM }
