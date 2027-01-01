package main

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/whaaaley/bloodhound/src/kinds"
	"github.com/whaaaley/bloodhound/src/modules"
	"github.com/whaaaley/bloodhound/src/read"
)

// sorted is a cleaned text whose kind is known.
type sorted struct {
	body, kind string
	llm        bool
}

// sortOut gives the weights.tsv of src/kinds. The kinds are learned from some texts, and the limits come from people's texts among others, as the learned table sorts them.
func sortOut(learns, others []sorted) string {
	table := looks(learns)
	for i, kind := range kinds.Names {
		var scores []float64
		for _, t := range others {
			if !t.llm && table.Guess(t.body) == kind {
				scores = append(scores, modules.Score(read.Read(t.body)))
			}
		}
		table.Limits[i] = border(scores)
	}
	return lines(table)
}

// border is the lowest score that at most 1 in 100 of these is above.
func border(scores []float64) float64 {
	slices.Sort(scores)
	return scores[len(scores)-1-len(scores)/100]
}

// looks learns how much each look speaks for each kind. No limits stand in it yet.
func looks(texts []sorted) kinds.Table {
	all, who := make([][]float64, len(texts)), make([]int, len(texts))
	for i, t := range texts {
		all[i], who[i] = kinds.Values(t.body), slices.Index(kinds.Names, t.kind)
	}
	sides := len(kinds.Names)
	table := kinds.Table{Limits: make([]float64, sides), Looks: make([][]float64, len(kinds.Looks))}
	examples := make([]example, len(texts))
	at := make([]int, len(kinds.Looks))
	// Every value divided by this keeps a text's values no longer than 1 together.
	long := 3 * math.Sqrt(float64(len(at)))
	for look := range at {
		at[look] = look
		column := make([]float64, len(all))
		for i, values := range all {
			column[i] = values[look]
		}
		middle, spread := usual(column)
		table.Looks[look] = []float64{round(middle), round(spread)}
		for i := range all {
			examples[i].at = at
			examples[i].values = append(examples[i].values, kinds.Off(column[i], middle, spread)/long)
		}
	}
	weights := part(examples, who, len(at), sides, 30000)
	for look := range at {
		for _, w := range weights[look*sides : (look+1)*sides] {
			table.Looks[look] = append(table.Looks[look], round(w/long))
		}
	}
	for _, start := range weights[len(at)*sides:] {
		table.Starts = append(table.Starts, round(start))
	}
	return table
}

func lines(t kinds.Table) string {
	var file strings.Builder
	line := func(name string, row []float64) {
		file.WriteString(name)
		for _, n := range row {
			fmt.Fprintf(&file, "\t%.4f", n)
		}
		file.WriteString("\n")
	}
	line("limit", t.Limits)
	line("start", t.Starts)
	for i, name := range kinds.Looks {
		line(name, t.Looks[i])
	}
	return file.String()
}

// usual gives the middle of a column and how far its values lie from it.
func usual(column []float64) (middle, spread float64) {
	for _, n := range column {
		middle += n / float64(len(column))
	}
	for _, n := range column {
		spread += (n - middle) * (n - middle) / float64(len(column))
	}
	return middle, max(math.Sqrt(spread), 1e-4)
}
