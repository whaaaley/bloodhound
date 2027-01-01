// Package grams scores the single words and signs of a text and each two that stand together, by how much likelier AI or people write them.
package grams

import (
	_ "embed"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode"
)

//go:embed weights.tsv
var file string

// Weight is what one gram counts: how rare it is, and how much it speaks for AI, or below 0 for people.
type Weight struct{ Rare, Speaks float64 }

// load reads the weights once. The first line holds what an empty text would get.
var load = sync.OnceValues(func() (map[string]Weight, float64) {
	head, rest, _ := strings.Cut(file, "\n")
	weights := map[string]Weight{}
	for line := range strings.Lines(rest) {
		v := strings.Split(strings.TrimSuffix(line, "\n"), "\t")
		weights[v[0]] = Weight{number(v[1]), number(v[2])}
	}
	return weights, number(head)
})

// number reads what bench/learn wrote.
func number(s string) float64 {
	n, err := strconv.ParseFloat(s, 64)
	if err != nil {
		panic("weights.tsv: " + err.Error())
	}
	return n
}

// Module has its weights from go run ./bench/learn.
type Module struct{}

func (Module) Name() string { return "grams" }

func (Module) Score(text string) float64 {
	weights, start := load()
	values := Values(text, func(gram string) float64 { return weights[gram].Rare })
	if len(values) == 0 {
		return 0
	}
	sum := start
	for _, gram := range order(values) {
		sum += values[gram] * weights[gram].Speaks
	}
	return sum
}

// Values weighs each gram of a text by how often it stands there and how rare it is elsewhere. All together have the length 1, so a long text counts no more than a short one.
func Values(text string, rare func(string) float64) map[string]float64 {
	values := map[string]float64{}
	for _, gram := range Split(text) {
		if rare(gram) > 0 {
			values[gram]++
		}
	}
	square := 0.0
	for _, gram := range order(values) {
		v := (1 + math.Log(values[gram])) * rare(gram)
		values[gram] = v
		square += v * v
	}
	for gram := range values {
		values[gram] /= math.Sqrt(square)
	}
	return values
}

// order is always the same, since a sum changes in its last digit with the order of its parts.
func order(values map[string]float64) []string { return slices.Sorted(maps.Keys(values)) }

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
