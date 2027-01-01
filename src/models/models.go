// Package models says which model wrote a text, and how sure that is.
package models

import (
	"cmp"
	_ "embed"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/whaaaley/bloodhound/src/modules"
	"github.com/whaaaley/bloodhound/src/read"
)

// People is what stands in the list beside the models.
const People = "people"

// Sure is how sure it is, in percent, that this model wrote the text, or people.
type Sure struct {
	Model   string
	Percent int
}

// Head is what bench/learn found beside the weights: how a score becomes how sure it is that an LLM wrote the text, how sharp the models are told apart, their names and their starts.
type Head struct {
	Slope, Start float64
	Sharp        float64
	Names        []string
	Starts       []float64
}

//go:embed models.tsv
var file string

var head = sync.OnceValue(func() Head { return Parse(file) })

// Guess gives every model and people, the surest first, 100% together. A text without a word gets none.
func Guess(text read.Text) []Sure {
	if strings.TrimSpace(text.Plain) == "" {
		return nil
	}
	h := head()
	llm := 1 / (1 + math.Exp(-h.Slope*modules.Score(text)-h.Start))
	speaks := slices.Clone(h.Starts)
	for i := range speaks {
		speaks[i] += text.Words.Speaks[i] + text.Runs.Speaks[i]
	}
	names, shares := append(make([]string, 0, 1+len(speaks)), People), append(make([]float64, 0, 1+len(speaks)), 1-llm)
	for i, share := range Shares(speaks, h.Sharp) {
		names, shares = append(names, h.Names[i]), append(shares, llm*share)
	}
	return percents(names, shares)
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

// Parse reads the four lines that bench/learn wrote.
func Parse(file string) Head {
	var rows [4][]string
	for i, line := range strings.SplitN(strings.TrimSuffix(file, "\n"), "\n", len(rows)) {
		rows[i] = strings.Split(line, "\t")
	}
	sure := numbers(rows[0])
	return Head{sure[0], sure[1], numbers(rows[1])[0], rows[2], numbers(rows[3])}
}

func numbers(all []string) []float64 {
	n := make([]float64, len(all))
	for i, s := range all {
		v, err := strconv.ParseFloat(s, 64)
		if err != nil {
			panic("models.tsv: " + err.Error())
		}
		n[i] = v
	}
	return n
}
