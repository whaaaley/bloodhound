package main

import (
	"math"
	"testing"
)

func TestLearnFindsWhatTellsTheSidesApart(t *testing.T) {
	var all []example
	for i := range 90 {
		// The first value stands on both sides, the second in LLMs' texts alone, the third in people's.
		e := example{at: []int{0, 2}, values: []float64{0.6, 0.8}, counts: 1}
		if i%3 == 0 {
			e = example{at: []int{0, 1}, values: []float64{0.6, 0.8}, llm: true, counts: 1}
		}
		all = append(all, e)
	}
	w, start := learn(all, 3, 10)
	if w[1] < 1 || w[2] > -1 || math.Abs(w[0]) > 0.1 || math.Abs(start) > 0.1 {
		t.Fatalf("got %v and %v", w, start)
	}
	// At the lowest point each weight equals the pull of its examples.
	pull := 0.0
	for _, e := range all {
		if e.llm {
			pull += 10 * 90.0 / 60 * 0.8 / (1 + math.Exp(start+0.6*w[0]+0.8*w[1]))
		}
	}
	if math.Abs(pull-w[1]) > 0.01 {
		t.Fatalf("the weight is %v and its pull %v", w[1], pull)
	}
}
