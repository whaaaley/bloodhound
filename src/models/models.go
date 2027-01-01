// Package models says which model wrote a text, and how sure that is.
package models

import (
	"cmp"
	_ "embed"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/whaaaley/bloodhound/src/clean"
	"github.com/whaaaley/bloodhound/src/modules"
	"github.com/whaaaley/bloodhound/src/modules/grams"
	"github.com/whaaaley/bloodhound/src/modules/letters"
	"github.com/whaaaley/bloodhound/src/tally"
)

// People is what stands in the list beside the models.
const People = "people"

// Sure is how sure it is, in percent, that this model wrote the text, or people.
type Sure struct {
	Model   string
	Percent int
}

// LLM turns a score into how sure it is that an LLM wrote the text.
type LLM struct{ Slope, Start float64 }

// Table holds what tells the models apart.
type Table struct {
	LLM    LLM
	Names  []string
	Sharp  float64
	Starts []float64
	Rare   map[string]float64
	Speaks map[string][]float64
}

//go:embed weights.tsv
var file string

var table = sync.OnceValue(func() Table { return Read(file) })

// Guess gives every model and people, the surest first, 100% together. A text without a word gets none.
func Guess(text string) []Sure {
	if strings.TrimSpace(text) == "" {
		return nil
	}
	t := table()
	llm := 1 / (1 + math.Exp(-t.LLM.Slope*modules.Score(text)-t.LLM.Start))
	names, shares := []string{People}, []float64{1 - llm}
	for i, share := range Shares(t.Speak(clean.Text(text)), t.Sharp) {
		names, shares = append(names, t.Names[i]), append(shares, llm*share)
	}
	return percents(names, shares)
}

// Speak gives how much a cleaned text speaks for each model.
func (t Table) Speak(text string) []float64 {
	speaks := slices.Clone(t.Starts)
	values := Values(text, func(piece string) float64 { return t.Rare[piece] })
	for _, piece := range slices.Sorted(maps.Keys(values)) {
		for i, weight := range t.Speaks[piece] {
			speaks[i] += values[piece] * weight
		}
	}
	return speaks
}

// Shares turns what speaks for each into shares that are 1 together. The sharper, the more the surest gets.
func Shares(speaks []float64, sharp float64) []float64 {
	most, sum := slices.Max(speaks), 0.0
	shares := make([]float64, len(speaks))
	for i, s := range speaks {
		shares[i] = math.Exp(sharp * (s - most))
		sum += shares[i]
	}
	for i := range shares {
		shares[i] /= sum
	}
	return shares
}

// Pieces gives the words, signs and pairs of a text, and its runs of letters, each kind by itself.
func Pieces(text string) [][]string {
	kinds := [][]string{grams.Split(text), letters.Split(text)}
	for kind, mark := range []string{"w", "l"} {
		for i, piece := range kinds[kind] {
			kinds[kind][i] = mark + piece
		}
	}
	return kinds
}

// Values weighs the pieces of a text. Each kind has the length 1.
func Values(text string, rare func(string) float64) map[string]float64 {
	values := map[string]float64{}
	for _, pieces := range Pieces(text) {
		maps.Copy(values, tally.Values(pieces, rare))
	}
	return values
}

// percents rounds the shares so that they stay 100 together: those that lost most get what is left. A score proves nothing, so the surest gets 99 at most, and the others what it leaves, as their shares are.
func percents(names []string, shares []float64) []Sure {
	type part struct {
		name  string
		share float64
	}
	parts := make([]part, len(names))
	for i, name := range names {
		parts[i] = part{name, shares[i]}
	}
	slices.SortStableFunc(parts, func(a, b part) int { return cmp.Compare(b.share, a.share) })
	if rest := 1 - parts[0].share; rest < 0.01 {
		parts[0].share = 0.99
		for i := range parts[1:] {
			parts[i+1].share *= 0.01 / max(rest, 1e-300)
		}
	}
	all, lost, left := make([]Sure, len(parts)), make([]int, len(parts)), 100
	for i, p := range parts {
		all[i], lost[i] = Sure{p.name, int(p.share * 100)}, i
		left -= all[i].Percent
	}
	over := func(i int) float64 {
		if all[i].Percent == 99 {
			return -1
		}
		return parts[i].share*100 - float64(all[i].Percent)
	}
	slices.SortStableFunc(lost, func(a, b int) int { return cmp.Compare(over(b), over(a)) })
	for _, i := range lost[:left] {
		all[i].Percent++
	}
	slices.SortStableFunc(all, func(a, b Sure) int { return b.Percent - a.Percent })
	return all
}

// Read takes what bench/learn wrote: how the score becomes a share, how sharp the answer is, the models, their starts, then each piece with how rare it is and how much it speaks for each model.
func Read(file string) Table {
	t := Table{Rare: map[string]float64{}, Speaks: map[string][]float64{}}
	for line := range strings.Lines(file) {
		v := strings.Split(strings.TrimSuffix(line, "\n"), "\t")
		switch {
		case t.LLM == LLM{}:
			t.LLM = LLM{number(v[0]), number(v[1])}
		case t.Sharp == 0:
			t.Sharp = number(v[0])
		case t.Names == nil:
			t.Names = v
		case t.Starts == nil:
			t.Starts = numbers(v)
		default:
			t.Rare[v[0]], t.Speaks[v[0]] = number(v[1]), numbers(v[2:])
		}
	}
	return t
}

func numbers(all []string) []float64 {
	n := make([]float64, len(all))
	for i, s := range all {
		n[i] = number(s)
	}
	return n
}

func number(s string) float64 {
	n, err := strconv.ParseFloat(s, 64)
	if err != nil {
		panic("weights.tsv: " + err.Error())
	}
	return n
}
