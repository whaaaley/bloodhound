// Package grams scores the single words and signs of a text and each two that stand together, by how much likelier LLMs or people write them.
package grams

import (
	_ "embed"
	"strings"
	"sync"
	"unicode"

	"github.com/whaaaley/bloodhound/src/tally"
)

//go:embed weights.tsv
var file string

var table = sync.OnceValue(func() tally.Table { return tally.Read(file) })

// Module has its weights from go run ./bench/learn.
type Module struct{}

func (Module) Name() string { return "grams" }

func (Module) Score(text string) float64 { return table().Score(Split(text)) }

// Split gives the words and signs of a text in small letters, then each two neighbors.
func Split(text string) []string {
	var one []string
	word := strings.Builder{}
	end := func() {
		if word.Len() > 0 {
			one = append(one, word.String())
			word.Reset()
		}
	}
	for _, r := range strings.ToLower(text) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '\'' && word.Len() > 0:
			word.WriteRune(r)
		case unicode.IsSpace(r):
			end()
		default:
			end()
			one = append(one, string(r))
		}
	}
	end()
	all := one
	for i := 1; i < len(one); i++ {
		all = append(all, one[i-1]+" "+one[i])
	}
	return all
}
