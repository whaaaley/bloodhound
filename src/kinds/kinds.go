// Package kinds finds what kind of text one is, and measures it by what people write in that kind.
package kinds

import (
	_ "embed"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/whaaaley/bloodhound/src/modules"
	"github.com/whaaaley/bloodhound/src/read"
)

// Names are the kinds bloodhound knows.
var Names = []string{"docs", "posts", "articles", "papers", "stories"}

// Table is what bench/learn found: for each kind its limit and its start, and for each look what is usual, its spread and how much it speaks for each kind.
type Table struct {
	Limits, Starts []float64
	Looks          [][]float64
}

//go:embed weights.tsv
var file string

var table = sync.OnceValue(func() Table { return Parse(file) })

// Score is how far a text lies above the limit of its kind: above 0 it reads like an LLM's.
func Score(text read.Text, kind string) float64 { return modules.Score(text) - Limit(kind) }

// Limit is the sum of the modules that 1 in 100 people's texts of a kind is above.
func Limit(kind string) float64 { return table().Limits[slices.Index(Names, kind)] }

// Guess names the kind a text is most likely of.
func Guess(text read.Text) string { return table().Guess(text.Plain) }

// Guess names the kind a text is most likely of by this table.
func (t Table) Guess(plain string) string {
	sums := slices.Clone(t.Starts)
	for i, value := range Values(plain) {
		look := t.Looks[i]
		for kind := range sums {
			sums[kind] += look[2+kind] * Off(value, look[0], look[1])
		}
	}
	return Names[slices.Index(sums, slices.Max(sums))]
}

// Off is how far a value lies from what is usual, at most 3 spreads, so that no look decides alone.
func Off(value, usual, spread float64) float64 {
	return max(-3, min(3, (value-usual)/spread))
}

// Parse reads what bench/learn wrote: the limits, the starts, then a line for each look.
func Parse(file string) Table {
	var rows [][]float64
	for line := range strings.Lines(file) {
		cells := strings.Split(strings.TrimSpace(line), "\t")
		row := make([]float64, 0, len(cells))
		for _, cell := range cells[1:] {
			n, err := strconv.ParseFloat(cell, 64)
			if err != nil {
				panic("weights.tsv: " + err.Error())
			}
			row = append(row, n)
		}
		rows = append(rows, row)
	}
	return Table{rows[0], rows[1], rows[2:]}
}

// Looks are what Values gives, in its order.
var Looks = []string{"heading", "list line", "code block", "inline code", "quote", "question", "I", "you", "he or she", "said", "-ed", "number", "sentence", "paragraph"}

// Values counts what tells the kinds apart, each beside the number of words. Roots keep a text full of one from drowning the rest.
func Values(plain string) []float64 {
	c := count(plain)
	values := make([]float64, 0, len(Looks))
	for _, n := range []int{c.headings, c.items, c.blocks, strings.Count(plain, "`") - 3*c.blocks, strings.Count(plain, `"`), strings.Count(plain, "?"), c.me, c.you, c.they, c.said, c.past, c.numbers} {
		values = append(values, math.Sqrt(float64(max(0, n))/float64(c.words)))
	}
	return append(values, math.Log(float64(c.words)/float64(max(1, c.ends))), math.Log(float64(c.words)/float64(max(1, c.paragraphs))))
}
