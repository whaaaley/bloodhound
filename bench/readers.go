package main

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/whaaaley/cant/bench/yard"
)

// readers is what stands in read.tsv: the seed of the order, the texts shown, and those of them that a reader approved.
type readers struct {
	seed     string
	approved map[string]bool    // by both writings, so a text that recant writes in another way is read again
	waiting  map[string][]shown // each writing that was shown since, by the first
}

// shown is both writings of a text, and when a reader could see them, in milliseconds since 1970.
type shown struct {
	both string
	at   int64
}

func parseReaders(file string) readers {
	r := readers{approved: map[string]bool{}, waiting: map[string][]shown{}}
	for line := range strings.Lines(file) {
		v := strings.Split(strings.TrimSpace(line), "\t")
		switch {
		case v[0] == "seed" && len(v) == 2:
			r.seed = v[1]
		case v[0] == "text" && len(v) == 4:
			r.waiting[v[1]] = append(r.waiting[v[1]], shown{v[2], number(v[3])})
		case v[0] == "approved" && len(v) == 2:
			if began := number(v[1]); began < math.MaxInt64 {
				r.approve(began)
			}
		}
	}
	return r
}

// approve takes what was last shown before the review began. A later writing was not read.
func (r readers) approve(began int64) {
	for _, writings := range r.waiting {
		both := ""
		for _, w := range writings {
			if w.at <= began {
				both = w.both
			}
		}
		if both != "" {
			r.approved[both] = true
		}
	}
	clear(r.waiting)
}

func number(s string) int64 {
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return math.MaxInt64 // a broken time approves nothing
	}
	return n
}

// pair is a text by AI and what recant made of it.
type pair struct{ before, after string }

// line is how a pair that was shown stands in read.tsv.
func (p pair) line(now int64) []string {
	return []string{"text", digest(p.before), p.both(), strconv.FormatInt(now, 10)}
}

func (p pair) both() string { return digest(p.before + "\x00" + p.after) }

// pick gives the pairs a reader sees: those that wait for approval, whatever recant makes of them now, or else the next 30.
// The order hangs on the seed alone, so no change to recant brings another draw.
func (r readers) pick(all []pair) []pair {
	var waiting, next []pair
	for _, p := range all {
		if len(r.waiting[digest(p.before)]) > 0 {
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
