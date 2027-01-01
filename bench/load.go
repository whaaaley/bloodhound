package main

import (
	"hash/fnv"
	"slices"

	"github.com/whaaaley/cant/bench/list"
	"github.com/whaaaley/cant/bench/yard"
)

// learns says whether modules may learn from a source of build. The other half sets the limit.
func learns(source string) bool {
	h := fnv.New32a()
	h.Write([]byte(source))
	return h.Sum32()%2 == 0
}

// choose gives the texts that set the limit, and those of one part.
func choose(all []list.Text, part string) (limit, texts []list.Text) {
	for _, t := range all {
		if t.Part == "build" && !learns(t.Source) {
			limit = append(limit, t)
		} else if t.Part == part {
			texts = append(texts, t)
		}
	}
	return limit, texts
}

func bodies(sets ...[]yard.Text) []string {
	var all []string
	for _, set := range sets {
		for _, t := range set {
			all = append(all, t.Body)
		}
	}
	return all
}

// after gives the texts as a rewriter leaves them.
func after(texts []yard.Text, r yard.Rewriter) []yard.Text {
	out := slices.Clone(texts)
	for i := range out {
		out[i].Body = r(out[i].Body)
	}
	return out
}
