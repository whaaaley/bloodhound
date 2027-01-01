// Package tally weighs the small pieces that a text is made of, by how much likelier LLMs or people write each.
package tally

import (
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
)

// Weight is what one piece counts: how rare it is, and how much it speaks for an LLM, or below 0 for people.
type Weight struct{ Rare, Speaks float64 }

// Table holds the weights of a module, and what an empty text would get.
type Table struct {
	weights map[string]Weight
	start   float64
}

// Read takes what bench/learn wrote.
func Read(file string) Table {
	head, rest, _ := strings.Cut(file, "\n")
	t := Table{map[string]Weight{}, number(head)}
	for line := range strings.Lines(rest) {
		v := strings.Split(strings.TrimSuffix(line, "\n"), "\t")
		t.weights[v[0]] = Weight{number(v[1]), number(v[2])}
	}
	return t
}

func number(s string) float64 {
	n, err := strconv.ParseFloat(s, 64)
	if err != nil {
		panic("weights.tsv: " + err.Error())
	}
	return n
}

// Score is 0 for a text without a piece that the table knows.
func (t Table) Score(pieces []string) float64 {
	values := Values(pieces, func(piece string) float64 { return t.weights[piece].Rare })
	if len(values) == 0 {
		return 0
	}
	sum := t.start
	for _, piece := range order(values) {
		sum += values[piece] * t.weights[piece].Speaks
	}
	return sum
}

// Values weighs each piece of a text by how often it stands there and how rare it is elsewhere. All together have the length 1, so a long text counts no more than a short one.
func Values(pieces []string, rare func(string) float64) map[string]float64 {
	values := map[string]float64{}
	for _, piece := range pieces {
		if rare(piece) > 0 {
			values[piece]++
		}
	}
	square := 0.0
	for _, piece := range order(values) {
		v := (1 + math.Log(values[piece])) * rare(piece)
		values[piece] = v
		square += v * v
	}
	for piece := range values {
		values[piece] /= math.Sqrt(square)
	}
	return values
}

// order is always the same, since a sum changes in its last digit with the order of its parts.
func order(values map[string]float64) []string { return slices.Sorted(maps.Keys(values)) }
