package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/whaaaley/bloodhound/bench/list"
	"github.com/whaaaley/bloodhound/src/kinds"
	"github.com/whaaaley/bloodhound/src/modules"
	"github.com/whaaaley/bloodhound/src/read"
)

// told is a text whose kind and writer are known.
type told struct {
	body, kind string
	llm        bool
}

// judged is what bloodhound made of it: the kind, the sum of the modules, and how far that lies above the limit of the kind.
type judged struct {
	told
	guess      string
	sum, score float64
}

// measuring gives the texts that nothing learned from: tune, the suite's topics that measure, and the people's texts of limits/ that only measure.
func measuring(tune []list.Text, bodies []string, suite, people []list.Written) []told {
	var texts []told
	for i, t := range tune {
		texts = append(texts, told{bodies[i], list.Kind(t.Kind), t.Side == "llm"})
	}
	for _, t := range suite {
		if list.Measures(t.Topic) {
			texts = append(texts, told{t.Body, list.Kind(t.Topic), true})
		}
	}
	for _, t := range people {
		if list.RoleOf(t.Topic) == list.Checks {
			texts = append(texts, told{t.Body, list.Kind(t.Topic), false})
		}
	}
	return texts
}

func judgeAll(texts []told) []judged {
	all := make([]judged, len(texts))
	for i, t := range texts {
		text := read.Read(t.body)
		guess := kinds.Guess(text)
		all[i] = judged{t, guess, modules.Score(text), kinds.Score(text, guess)}
	}
	return all
}

// byKind is a table of the kinds. For each it says how many of 100 LLM texts are found and how many of 100 people's are flagged, by the limit of each kind and by one for all.
func byKind(texts []told) string {
	all := judgeAll(texts)
	var sums []float64
	for _, t := range all {
		if !t.llm {
			sums = append(sums, t.sum)
		}
	}
	slices.Sort(sums)
	one := sums[len(sums)-1-len(sums)/100]
	var table strings.Builder
	fmt.Fprintln(&table, "| Kind | People | LLM | Kind right | Found | False alarms | Found, one limit | False alarms, one limit |\n| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |")
	for _, kind := range append(slices.Clone(kinds.Names), "all") {
		of := slices.DeleteFunc(slices.Clone(all), func(t judged) bool { return kind != "all" && t.kind != kind })
		people := slices.DeleteFunc(slices.Clone(of), func(t judged) bool { return t.llm })
		llm := slices.DeleteFunc(slices.Clone(of), func(t judged) bool { return !t.llm })
		above := func(t judged) bool { return t.score > 0 }
		aboveOne := func(t judged) bool { return t.sum > one }
		fmt.Fprintf(&table, "| %s | %d | %d | %.1f | %.1f | %.1f | %.1f | %.1f |\n", kind, len(people), len(llm),
			of100(of, func(t judged) bool { return t.guess == t.kind }), of100(llm, above), of100(people, above), of100(llm, aboveOne), of100(people, aboveOne))
	}
	return table.String()
}

func of100(texts []judged, is func(judged) bool) float64 {
	n := 0
	for _, t := range texts {
		if is(t) {
			n++
		}
	}
	return 100 * float64(n) / float64(max(1, len(texts)))
}
