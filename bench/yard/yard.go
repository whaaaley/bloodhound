// Package yard measures a detector and a rewriter against each other, as docs/yardstick.md says.
package yard

import (
	"fmt"
	"math"
	"slices"
	"strings"
)

// Text is one text whose writer is known.
type Text struct {
	Source, Model string
	AI            bool
	Body          string
}

// Detector gives a text a score, higher the more it reads like an AI's.
type Detector func(string) float64

// Rewriter takes AI's habits out of a text.
type Rewriter func(string) string

// Range is a number and where it lies in 95 of 100 draws, in points of 100.
type Range struct{ Value, Low, High float64 }

// String says none for a number that no draw could give, since 0 is a number too.
func (r Range) String() string {
	if math.IsNaN(r.Value) {
		return " none"
	}
	return fmt.Sprintf("%5.1f (%.1f to %.1f)", r.Value, r.Low, r.High)
}

// Row is what a detector does on some of the texts.
type Row struct {
	Name        string
	People, AI  int
	Hits, False Range
	// Even is the hit rate at the limit where the people of all these texts have 1% false alarms, which makes detectors comparable.
	Even Range
}

// Verdict says whether the new tool stays, and each reason against it.
type Verdict struct {
	Kept    bool
	Reasons []string
	Gain    Range
}

// Measure gives the detector's numbers on texts: all of them first, then by length. Limit holds the texts that set the limit.
func Measure(limit, texts []Text, d Detector) []Row {
	words := func(from, to int) func(Text) bool {
		return func(t Text) bool { n := len(strings.Fields(t.Body)); return n >= from && n < to }
	}
	long := int(^uint(0) >> 1)
	return rows(limit, texts, d, []string{"all", "under 150 words", "150 to 299", "300 or more"},
		[]func(Text) bool{words(0, long), words(0, 150), words(150, 300), words(300, long)})
}

// Models gives the detector's numbers on the texts of each model, all beside the same people.
func Models(limit, texts []Text, d Detector) []Row {
	var names []string
	for _, t := range texts {
		if t.AI {
			names = append(names, t.Model)
		}
	}
	slices.Sort(names)
	names = slices.Compact(names)
	takes := make([]func(Text) bool, len(names))
	for i, name := range names {
		takes[i] = func(t Text) bool { return !t.AI || t.Model == name }
	}
	return rows(limit, texts, d, names, takes)
}

func rows(limit, texts []Text, d Detector, names []string, takes []func(Text) bool) []Row {
	set, all := score(limit, d), score(texts, d)
	out := make([]Row, len(names))
	for i, take := range takes {
		some := slices.Clone(all)
		out[i].Name = names[i]
		for j := range some {
			some[j].out = !take(texts[j])
			if !some[j].out && some[j].ai {
				out[i].AI++
			} else if !some[j].out {
				out[i].People++
			}
		}
		out[i].Hits = draw(set, some, func(a, b []float64) float64 { return share(some, b, border(set, a), true) })
		out[i].Even = draw(set, some, func(_, b []float64) float64 { return share(some, b, border(all, b), true) })
		out[i].False = draw(set, some, func(a, b []float64) float64 { return share(some, b, border(set, a), false) })
	}
	return out
}

// Detectors holds new against old, on the texts and on what the rewriter makes of them.
func Detectors(limit, texts []Text, r Rewriter, old, new Detector) Verdict {
	rewritten := make([]Text, len(texts))
	for i, t := range texts {
		rewritten[i] = t
		if t.AI {
			rewritten[i].Body = r(t.Body)
		}
	}
	was, is := score(limit, old), score(limit, new)
	var v Verdict
	gained := false
	for _, set := range []struct {
		texts []Text
		where string
	}{{texts, ""}, {rewritten, " in rewritten texts"}} {
		before, after := score(set.texts, old), score(set.texts, new)
		gain := draw(was, before, func(a, b []float64) float64 {
			return share(after, b, border(is, a), true) - share(before, b, border(was, a), true)
		})
		fair := draw(was, before, func(_, b []float64) float64 {
			return share(after, b, border(after, b), true) - share(before, b, border(before, b), true)
		})
		if gain.High < 0 || fair.High < 0 {
			v.Reasons = append(v.Reasons, "finds less than before"+set.where)
		}
		if gain.Low > 0 && fair.Value > 0 && !gained {
			gained, v.Gain = true, gain
		} else if !gained && set.where == "" {
			v.Gain = gain
		}
	}
	if !gained {
		v.Reasons = append(v.Reasons, "finds no more than before")
	}
	after := score(texts, new)
	if wrong := draw(is, after, func(a, b []float64) float64 { return share(after, b, border(is, a), false) }); wrong.Low > 1 {
		v.Reasons = append(v.Reasons, fmt.Sprintf("flags too many people: %.1f in 100", wrong.Value))
	}
	v.Kept = len(v.Reasons) == 0
	return v
}

// Rewriters holds new against old, by what the detector still finds.
func Rewriters(limit, texts []Text, d Detector, old, new Rewriter) Verdict {
	set := score(limit, d)
	before, after := make([]Text, len(texts)), make([]Text, len(texts))
	faults, first := map[string]int{}, map[string]string{}
	changed, words := 0, 0
	for i, t := range texts {
		before[i], after[i] = t, t
		before[i].Body, after[i].Body = old(t.Body), new(t.Body)
		for _, fault := range Faults(t.Body, after[i].Body) {
			what, _, _ := strings.Cut(fault, ": ")
			faults[what]++
			if first[what] == "" {
				first[what] = fault
			}
		}
		if !t.AI {
			a := strings.Fields(t.Body)
			words += len(a)
			if t.Body != after[i].Body {
				changed += differ(a, strings.Fields(after[i].Body))
			}
		}
	}
	was, is := score(before, d), score(after, d)
	v := Verdict{Gain: draw(set, was, func(a, b []float64) float64 {
		at := border(set, a)
		return share(was, b, at, true) - share(is, b, at, true)
	})}
	if v.Gain.High < 0 {
		v.Reasons = append(v.Reasons, "hides less than before")
	}
	if v.Gain.Low <= 0 {
		v.Reasons = append(v.Reasons, "hides no more than before")
	}
	for what, n := range faults {
		v.Reasons = append(v.Reasons, fmt.Sprintf("%s, in %d texts, such as %s", what, n, first[what]))
	}
	slices.Sort(v.Reasons)
	if 50*changed > words {
		v.Reasons = append(v.Reasons, fmt.Sprintf("people's texts changed: %.1f in 100 words", 100*float64(changed)/float64(words)))
	}
	v.Kept = len(v.Reasons) == 0
	return v
}

// differ counts the words of a that have no counterpart in b, or the other way round, whichever is more.
func differ(a, b []string) int {
	row := make([]int, len(b)+1)
	for _, x := range a {
		corner := 0
		for j, y := range b {
			above := row[j+1]
			if x == y {
				row[j+1] = corner + 1
			} else {
				row[j+1] = max(above, row[j])
			}
			corner = above
		}
	}
	return max(len(a), len(b)) - row[len(b)]
}
