// Package modules holds cant's algorithms, one folder each, and the list that turns them on.
package modules

import (
	"github.com/whaaaley/cant/src/modules/grams"
	"github.com/whaaaley/cant/src/modules/rhythm"
)

// Module is one way to tell an AI's text from a person's. It reads the whole text and never another module.
type Module interface {
	Name() string
	// Score is higher the more the text reads like an AI's, and 0 where the module can't tell.
	Score(text string) float64
}

// All are the modules that are on, in the order they are shown.
func All() []Module { return []Module{grams.Module{}, rhythm.Module{}} }

// Score adds up what each module that is on says about the text.
func Score(text string) float64 {
	sum := 0.0
	for _, module := range All() {
		sum += module.Score(text)
	}
	return sum
}
