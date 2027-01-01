// Package yard measures a detector, and holds a new one against the old, as docs/yardstick.md says.
package yard

import (
	"fmt"
	"math"
	"slices"
	"strings"
)

// Text is one text whose writer is known.
type Text struct {
	Source, Model, Kind string
	LLM                 bool
	Body                string
}

// Detector gives a text a score, higher the more it reads like an LLM's.
type Detector func(string) float64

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
	People, LLM int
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
		if t.LLM {
			names = append(names, t.Model)
		}
	}
	slices.Sort(names)
	names = slices.Compact(names)
	takes := make([]func(Text) bool, len(names))
	for i, name := range names {
		takes[i] = func(t Text) bool { return !t.LLM || t.Model == name }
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
			if !some[j].out && some[j].llm {
				out[i].LLM++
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

// Detectors holds new against old.
func Detectors(limit, texts []Text, old, new Detector) Verdict {
	was, is := score(limit, old), score(limit, new)
	before, after := score(texts, old), score(texts, new)
	v := Verdict{Gain: draw(was, before, func(a, b []float64) float64 {
		return share(after, b, border(is, a), true) - share(before, b, border(was, a), true)
	})}
	fair := draw(was, before, func(_, b []float64) float64 {
		return share(after, b, border(after, b), true) - share(before, b, border(before, b), true)
	})
	if v.Gain.High < 0 || fair.High < 0 {
		v.Reasons = append(v.Reasons, "finds less than before")
	}
	if v.Gain.Low <= 0 || fair.Value <= 0 {
		v.Reasons = append(v.Reasons, "finds no more than before")
	}
	if wrong := draw(is, after, func(a, b []float64) float64 { return share(after, b, border(is, a), false) }); wrong.Low > 1 {
		v.Reasons = append(v.Reasons, fmt.Sprintf("flags too many people: %.1f in 100", wrong.Value))
	}
	v.Kept = len(v.Reasons) == 0
	return v
}

// Ranks is of 100 pairs, one text by an LLM and one by a person, in how many the LLM's has the higher score. A draw counts half.
func Ranks(texts []Text, d Detector) float64 {
	var people, llm []float64
	for _, t := range texts {
		if t.LLM {
			llm = append(llm, d(t.Body))
		} else {
			people = append(people, d(t.Body))
		}
	}
	slices.Sort(people)
	twice := 0
	for _, x := range llm {
		below, _ := slices.BinarySearch(people, x)
		above, _ := slices.BinarySearch(people, math.Nextafter(x, math.Inf(1)))
		twice += below + above
	}
	return 50 * float64(twice) / float64(len(people)*len(llm))
}
