package main

import (
	"slices"
	"strings"

	"github.com/whaaaley/cant/bench/yard"
)

// readers is what stands in read.tsv: the seed of the order, the texts shown, and those of them that a reader approved.
type readers struct {
	seed     string
	approved map[string]bool
	waiting  map[string]bool
}

func parseReaders(file string) readers {
	r := readers{approved: map[string]bool{}, waiting: map[string]bool{}}
	for line := range strings.Lines(file) {
		switch what, which, _ := strings.Cut(strings.TrimSpace(line), "\t"); what {
		case "seed":
			r.seed = which
		case "text":
			r.waiting[which] = true
		case "approved":
			for text := range r.waiting {
				r.approved[text] = true
			}
			clear(r.waiting)
		}
	}
	return r
}

// pick gives the texts a reader sees: those that wait for approval, whatever recant makes of them now, or else the next 30.
// The order hangs on the seed alone, so no change to recant brings another draw.
func (r readers) pick(texts []yard.Text, changed func(yard.Text) bool) (shown, fresh []yard.Text) {
	for _, t := range texts {
		if r.waiting[digest(t.Body)] {
			shown = append(shown, t)
		}
	}
	if len(shown) > 0 {
		return shown, nil
	}
	for _, t := range texts {
		if changed(t) && !r.approved[digest(t.Body)] {
			fresh = append(fresh, t)
		}
	}
	slices.SortFunc(fresh, func(a, b yard.Text) int { return strings.Compare(digest(r.seed+a.Body), digest(r.seed+b.Body)) })
	fresh = fresh[:min(30, len(fresh))]
	return fresh, fresh
}
