// Package grams scores the single words and signs of a text and each two that stand together, by how much likelier LLMs or people write them.
package grams

import "github.com/whaaaley/bloodhound/src/read"

// Module has its weights from go run ./bench/learn.
type Module struct{}

func (Module) Name() string { return "grams" }

func (Module) Score(text read.Text) float64 { return text.Words.LLM }
