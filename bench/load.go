package main

import (
	"crypto/sha256"
	"fmt"
	"hash/fnv"
	"slices"
	"strings"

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

// bodies gives each text once, in the order of their checksums, so that a program learns nothing from where a text stands.
func bodies(sets ...[]yard.Text) []string {
	var all []string
	for _, set := range sets {
		for _, t := range set {
			all = append(all, t.Body)
		}
	}
	slices.SortFunc(all, func(a, b string) int { return strings.Compare(digest(a), digest(b)) })
	return slices.Compact(all)
}

func digest(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }

// after gives the texts as a rewriter leaves them.
func after(texts []yard.Text, r yard.Rewriter) []yard.Text {
	out := slices.Clone(texts)
	for i := range out {
		out[i].Body = r(out[i].Body)
	}
	return out
}
