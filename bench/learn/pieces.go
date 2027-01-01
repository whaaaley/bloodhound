package main

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"

	"github.com/whaaaley/bloodhound/src/tally"
)

type text struct {
	body   string
	llm    bool
	counts float64
}

const (
	least = 5   // texts a piece has to stand in
	trust = 100 // tried from 1 to 300, flat above 30
)

// weigh gives the lines of weights.tsv: the start, then each piece that split finds, with how rare it is and how much it speaks for an LLM. Part is how much the module says beside the others.
func weigh(texts []text, split func(string) []string, part float64) string {
	in := map[string]int{}
	for _, t := range texts {
		all := split(t.body)
		slices.Sort(all)
		for _, piece := range slices.Compact(all) {
			in[piece]++
		}
	}
	var names []string
	for piece, n := range in {
		if n >= least {
			names = append(names, piece)
		}
	}
	slices.Sort(names)
	at, rare := map[string]int{}, map[string]float64{}
	for i, piece := range names {
		at[piece] = i
		rare[piece] = round(math.Log(float64(1+len(texts))/float64(1+in[piece])) + 1)
	}
	examples := make([]example, len(texts))
	for i, t := range texts {
		examples[i].llm, examples[i].counts = t.llm, t.counts
		values := tally.Values(split(t.body), func(piece string) float64 { return rare[piece] })
		for _, piece := range slices.Sorted(maps.Keys(values)) {
			examples[i].at = append(examples[i].at, at[piece])
			examples[i].values = append(examples[i].values, values[piece])
		}
	}
	weights, start := learn(examples, len(names), trust)
	var file strings.Builder
	fmt.Fprintf(&file, "%.4f\n", part*start)
	for i, piece := range names {
		fmt.Fprintf(&file, "%s\t%.4f\t%.4f\n", piece, rare[piece], part*weights[i])
	}
	return file.String()
}

func round(n float64) float64 { return math.Round(n*1e4) / 1e4 }
