package main

import (
	"fmt"
	"math"
	"strings"

	"github.com/whaaaley/bloodhound/src/modules/rhythm"
)

const (
	firm     = 90  // tried in the learning half alone, as is the share
	beatPart = 0.1 // of what it says, beside grams, since both see some of the same
)

// beat gives the lines of rhythm's weights.tsv: the start, then each value with what is usual, its spread and how much it speaks for an LLM.
func beat(texts []text) string {
	size := len(rhythm.Names)
	examples, rows := []example{}, [][]float64{}
	for _, t := range texts {
		if values := rhythm.Values(t.body); values != nil {
			examples, rows = append(examples, example{llm: t.llm, counts: t.counts}), append(rows, values)
		}
	}
	usual, spread := make([]float64, size), make([]float64, size)
	for i := range size {
		for _, row := range rows {
			usual[i] += row[i] / float64(len(rows))
		}
		for _, row := range rows {
			spread[i] += (row[i] - usual[i]) * (row[i] - usual[i]) / float64(len(rows))
		}
		usual[i], spread[i] = round(usual[i]), max(round(math.Sqrt(spread[i])), 1e-4)
		for k, row := range rows {
			examples[k].at = append(examples[k].at, i)
			examples[k].values = append(examples[k].values, rhythm.Off(row[i], usual[i], spread[i]))
		}
	}
	weights, start := learn(examples, size, firm)
	var file strings.Builder
	fmt.Fprintf(&file, "%.4f\n", beatPart*start)
	for i, name := range rhythm.Names {
		fmt.Fprintf(&file, "%s\t%.4f\t%.4f\t%.4f\n", name, usual[i], spread[i], beatPart*weights[i])
	}
	return file.String()
}
