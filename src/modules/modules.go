// Package modules holds bloodhound's algorithms, one folder each, and the list that turns them on.
package modules

import (
	"github.com/whaaaley/bloodhound/src/clean"
	"github.com/whaaaley/bloodhound/src/modules/grams"
	"github.com/whaaaley/bloodhound/src/modules/letters"
	"github.com/whaaaley/bloodhound/src/modules/rhythm"
)

// Module is one way to tell an LLM's text from a person's. It reads the whole text and never another module.
type Module interface {
	Name() string
	// Score is higher the more the text reads like an LLM's, and 0 where the module can't tell.
	Score(text string) float64
}

// All are the modules that are on, in the order they are shown.
func All() []Module { return []Module{grams.Module{}, letters.Module{}, rhythm.Module{}} }

// Score adds up what each module that is on says about the text, once it has the look of those they learned from.
func Score(text string) float64 {
	text = clean.Text(text)
	sum := 0.0
	for _, module := range All() {
		sum += module.Score(text)
	}
	return sum
}
