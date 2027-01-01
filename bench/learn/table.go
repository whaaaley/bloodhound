package main

import (
	"maps"
	"slices"
	"strconv"
	"strings"
)

// table tells the models apart while they are learned, by the pieces themselves. Package read does the same with keys.
type table struct {
	names  []string
	starts []float64
	rare   map[string]float64
	speaks map[string][]float64
}

// parse reads what separate wrote.
func parse(head, pieces string) (table, error) {
	lines := strings.Split(head, "\n")
	t := table{names: strings.Split(lines[0], "\t"), rare: map[string]float64{}, speaks: map[string][]float64{}}
	var err error
	if t.starts, err = numbers(strings.Split(lines[1], "\t")); err != nil {
		return table{}, err
	}
	for line := range strings.Lines(pieces) {
		v := strings.Split(strings.TrimSuffix(line, "\n"), "\t")
		n, err := numbers(v[1:])
		if err != nil {
			return table{}, err
		}
		t.rare[v[0]], t.speaks[v[0]] = n[0], n[1:]
	}
	return t, nil
}

// speak gives how much a cleaned text speaks for each model.
func (t table) speak(text string) []float64 {
	speaks := slices.Clone(t.starts)
	values := both(text, func(piece string) float64 { return t.rare[piece] })
	for _, piece := range slices.Sorted(maps.Keys(values)) {
		for i, weight := range t.speaks[piece] {
			speaks[i] += values[piece] * weight
		}
	}
	return speaks
}

// marked gives the words, signs and pairs of a text, and its runs of letters, each with the mark of its kind.
func marked(text string) [][]string {
	kinds := [][]string{words(text), runs(text)}
	for kind, mark := range []string{wordMark, runMark} {
		for i, piece := range kinds[kind] {
			kinds[kind][i] = mark + piece
		}
	}
	return kinds
}

const (
	wordMark = "w"
	runMark  = "l"
)

// both weighs the pieces of a text. Each kind has the length 1.
func both(text string, rare func(string) float64) map[string]float64 {
	values := map[string]float64{}
	for _, pieces := range marked(text) {
		maps.Copy(values, weighed(pieces, rare))
	}
	return values
}

func numbers(all []string) ([]float64, error) {
	n := make([]float64, len(all))
	for i, s := range all {
		var err error
		if n[i], err = strconv.ParseFloat(s, 64); err != nil {
			return nil, err
		}
	}
	return n, nil
}
