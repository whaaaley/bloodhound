package main

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"

	"github.com/whaaaley/cant/src/modules/grams"
)

type text struct {
	body string
	ai   bool
}

const (
	least = 5   // texts a gram has to stand in
	trust = 100 // tried from 1 to 300, flat above 30
)

// weigh gives the lines of weights.tsv: the start, then each gram with how rare it is and how much it speaks for AI.
func weigh(texts []text) string {
	in := map[string]int{}
	for _, t := range texts {
		all := grams.Split(t.body)
		slices.Sort(all)
		for _, gram := range slices.Compact(all) {
			in[gram]++
		}
	}
	var names []string
	for gram, n := range in {
		if n >= least {
			names = append(names, gram)
		}
	}
	slices.Sort(names)
	at, rare := map[string]int{}, map[string]float64{}
	for i, gram := range names {
		at[gram] = i
		rare[gram] = round(math.Log(float64(1+len(texts))/float64(1+in[gram])) + 1)
	}
	examples := make([]example, len(texts))
	for i, t := range texts {
		examples[i].ai = t.ai
		values := grams.Values(t.body, func(gram string) float64 { return rare[gram] })
		for _, gram := range slices.Sorted(maps.Keys(values)) {
			examples[i].at = append(examples[i].at, at[gram])
			examples[i].values = append(examples[i].values, values[gram])
		}
	}
	weights, start := learn(examples, len(names), trust)
	var file strings.Builder
	fmt.Fprintf(&file, "%.4f\n", start)
	for i, gram := range names {
		fmt.Fprintf(&file, "%s\t%.4f\t%.4f\n", gram, rare[gram], weights[i])
	}
	return file.String()
}

func round(n float64) float64 { return math.Round(n*1e4) / 1e4 }
