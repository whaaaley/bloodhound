package yard

import (
	"math"
	"slices"
)

const draws = 1000

// scored is what the yardstick keeps of a text.
type scored struct {
	source int
	llm    bool
	out    bool // left out of the count, though its source is drawn
	score  float64
}

func score(texts []Text, d Detector) []scored {
	sources := map[string]int{}
	all := make([]scored, len(texts))
	for i, t := range texts {
		if _, ok := sources[t.Source]; !ok {
			sources[t.Source] = len(sources)
		}
		all[i] = scored{source: sources[t.Source], llm: t.LLM, score: d(t.Body)}
	}
	return all
}

// border is the lowest limit at which at most 1 in 100 people's texts has a higher score, and no number without people. Times says how often each source was drawn.
func border(set []scored, times []float64) float64 {
	type person struct{ score, times float64 }
	people, total := make([]person, 0, len(set)), 0.0
	for _, s := range set {
		if n := times[s.source]; !s.llm && n > 0 {
			people = append(people, person{s.score, n})
			total += n
		}
	}
	if len(people) == 0 {
		return math.NaN()
	}
	slices.SortFunc(people, func(a, b person) int {
		if a.score > b.score {
			return -1
		} else if a.score < b.score {
			return 1
		}
		return 0
	})
	above, limit := 0.0, people[0].score
	for i := 0; i < len(people); {
		if above > total/100 {
			break
		}
		limit = people[i].score
		for ; i < len(people) && people[i].score == limit; i++ {
			above += people[i].times
		}
	}
	return limit
}

// share is how many of 100 texts on one side lie above the limit, and no number where none was drawn or no limit stands.
func share(set []scored, times []float64, limit float64, llm bool) float64 {
	above, total := 0.0, 0.0
	for _, s := range set {
		if s.llm != llm || s.out {
			continue
		}
		total += times[s.source]
		if s.score > limit {
			above += times[s.source]
		}
	}
	if total == 0 || math.IsNaN(limit) {
		return math.NaN()
	}
	return 100 * above / total
}

// draw gives the number for the texts as they are, and its range over draws of whole sources from both sets.
func draw(limit, texts []scored, number func(a, b []float64) float64) Range {
	dice := dice(2026)
	a, b := ones(limit), ones(texts)
	got := Range{Value: number(a, b)}
	all := make([]float64, 0, draws)
	for range draws {
		dice.throw(a)
		dice.throw(b)
		if n := number(a, b); !math.IsNaN(n) {
			all = append(all, n)
		}
	}
	if len(all) == 0 {
		return Range{math.NaN(), math.NaN(), math.NaN()}
	}
	slices.Sort(all)
	got.Low, got.High = all[len(all)*25/1000], all[max(1, len(all)*975/1000)-1]
	return got
}

func ones(set []scored) []float64 {
	most := -1
	for _, s := range set {
		most = max(most, s.source)
	}
	return slices.Repeat([]float64{1}, most+1)
}

// dice is Steele and Vigna's SplitMix64, seeded, so that the same texts give the same range.
type dice uint64

func (d *dice) next(below int) int {
	*d += 0x9e3779b97f4a7c15
	z := uint64(*d)
	z = (z ^ z>>30) * 0xbf58476d1ce4e5b9
	z = (z ^ z>>27) * 0x94d049bb133111eb
	return int((z ^ z>>31) % uint64(below))
}

// throw draws as many sources as there are, each as often as it comes up.
func (d *dice) throw(times []float64) {
	clear(times)
	for range times {
		times[d.next(len(times))]++
	}
}

// Limit is the score above which a text is flagged, set by the people among the texts.
func Limit(texts []Text, d Detector) float64 {
	set := score(texts, d)
	times := make([]float64, len(texts))
	for i := range times {
		times[i] = 1
	}
	return border(set, times)
}
