// Package letters scores each run of two to four letters and signs, across words too, by how much likelier LLMs or people write it.
package letters

import (
	_ "embed"
	"strings"
	"sync"

	"github.com/whaaaley/bloodhound/src/tally"
)

//go:embed weights.tsv
var file string

var table = sync.OnceValue(func() tally.Table { return tally.Read(file) })

// Module has its weights from go run ./bench/learn.
type Module struct{}

func (Module) Name() string { return "letters" }

func (Module) Score(text string) float64 { return table().Score(Split(text)) }

// Split gives each run, with every gap as one space.
func Split(text string) []string {
	letters := []rune(strings.Join(strings.Fields(text), " "))
	var runs []string
	for size := 2; size <= 4; size++ {
		for i := size; i <= len(letters); i++ {
			runs = append(runs, string(letters[i-size:i]))
		}
	}
	return runs
}
