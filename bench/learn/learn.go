package main

import (
	"math"
	"slices"
)

// example is a text as a module sees it, its values by their place in the list of weights.
type example struct {
	at     []int
	values []float64
	llm    bool
	counts float64 // how much it counts beside the others of its side
}

// learn finds the weights and the start of a logistic regression. Both sides count the same, however many texts each has.
// Trust says how far the weights may follow the texts: with little of it they stay near 0.
// It is Nesterov's gradient descent, which starts its swing again whenever a step leads uphill.
func learn(examples []example, size int, trust float64) (weights []float64, start float64) {
	side := map[bool]float64{}
	for _, e := range examples {
		side[e.llm] += e.counts
	}
	share := func(e example) float64 { return e.counts * trust * float64(len(examples)) / (2 * side[e.llm]) }
	// The last place is the start, which nothing pulls to 0.
	now, last := make([]float64, size+1), make([]float64, size+1)
	slope := make([]float64, size+1)
	// The steepest the slope can change: each text's values have the length 1, and the start adds another 1.
	steep := 1.0
	for _, e := range examples {
		steep += share(e) / 2
	}
	step, swing, before := 64/steep, 1.0, math.Inf(1)
	for range 20000 {
		ahead := (swing - 1) / (swing + 2)
		point := make([]float64, size+1)
		for i := range point {
			point[i] = now[i] + ahead*(now[i]-last[i])
		}
		loss := 0.0
		for i, w := range point[:size] {
			slope[i] = w
			loss += w * w / 2
		}
		slope[size] = 0
		for _, e := range examples {
			sum, want := point[size], -1.0
			if e.llm {
				want = 1
			}
			for k, i := range e.at {
				sum += e.values[k] * point[i]
			}
			loss += share(e) * math.Log1p(math.Exp(-want*sum))
			pull := -want * share(e) / (1 + math.Exp(want*sum))
			for k, i := range e.at {
				slope[i] += pull * e.values[k]
			}
			slope[size] += pull
		}
		if loss > before*(1+1e-12) {
			step, swing, before = step/2, 1, math.Inf(1)
			last = slices.Clone(now)
			continue
		}
		if before-loss < 1e-9*loss {
			break
		}
		before, last = loss, slices.Clone(now)
		for i := range now {
			now[i] = point[i] - step*slope[i]
		}
		swing++
	}
	return now[:size], now[size]
}
