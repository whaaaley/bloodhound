package main

import (
	"slices"
	"strings"

	"github.com/whaaaley/cant/bench/yard"
)

// readers is what stands in read.tsv: the seed of the order, the texts shown, and those of them that a reader approved.
type readers struct {
	seed     string
	approved map[string]bool   // by both writings, so a text that recant writes in another way is read again
	waiting  map[string]string // both writings as last shown, by the first
}

func parseReaders(file string) readers {
	r := readers{approved: map[string]bool{}, waiting: map[string]string{}}
	for line := range strings.Lines(file) {
		switch what, which, _ := strings.Cut(strings.TrimSpace(line), "\t"); what {
		case "seed":
			r.seed = which
		case "text":
			first, both, _ := strings.Cut(which, "\t")
			r.waiting[first] = both
		case "approved":
			for _, both := range r.waiting {
				r.approved[both] = true
			}
			clear(r.waiting)
		}
	}
	return r
}

// pair is a text by AI and what recant made of it.
type pair struct{ before, after string }

// line is how a pair that was shown stands in read.tsv.
func (p pair) line() []string { return []string{"text", digest(p.before), p.both()} }

func (p pair) both() string { return digest(p.before + "\x00" + p.after) }

// pick gives the pairs a reader sees: those that wait for approval, whatever recant makes of them now, or else the next 30.
// The order hangs on the seed alone, so no change to recant brings another draw.
func (r readers) pick(all []pair) []pair {
	var waiting, next []pair
	for _, p := range all {
		if r.waiting[digest(p.before)] != "" {
			waiting = append(waiting, p)
		} else if p.before != p.after && !r.approved[p.both()] {
			next = append(next, p)
		}
	}
	if len(waiting) > 0 {
		return waiting
	}
	slices.SortFunc(next, func(a, b pair) int { return strings.Compare(digest(r.seed+a.before), digest(r.seed+b.before)) })
	return next[:min(30, len(next))]
}

// couple pairs each text by AI with what recant made of it.
func couple(texts []yard.Text, r yard.Rewriter) []pair {
	var all []pair
	for _, t := range texts {
		if t.AI {
			all = append(all, pair{t.Body, r(t.Body)})
		}
	}
	return all
}
