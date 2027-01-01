package cli

import (
	"fmt"
	"math"
	"strings"

	"github.com/whaaaley/bloodhound/src/models"
	"github.com/whaaaley/bloodhound/src/modules"
	"github.com/whaaaley/bloodhound/src/read"
)

// answer is what bloodhound says about one text.
type answer struct {
	File   string  `json:"file"`
	Score  float64 `json:"score"`
	Models []model `json:"models"`
}

type model struct {
	Model string  `json:"model"`
	Sure  float64 `json:"sure"`
}

func ask(name, raw string) answer {
	text := read.Read(raw)
	a := answer{name, math.Round(modules.Score(text)*1000) / 1000, []model{}}
	for _, guess := range models.Guess(text) {
		a.Models = append(a.Models, model{guess.Model, float64(guess.Percent) / 100})
	}
	return a
}

// String is the score and the name, and below it a line for each model.
func (a answer) String() string {
	var lines strings.Builder
	fmt.Fprintf(&lines, "%.3f  %s\n", a.Score, a.File)
	for _, m := range a.Models {
		fmt.Fprintf(&lines, "    %3.0f%%  %s\n", 100*m.Sure, m.Model)
	}
	return lines.String()
}
