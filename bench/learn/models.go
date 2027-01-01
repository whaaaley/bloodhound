package main

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
	"sync"

	"github.com/whaaaley/bloodhound/bench/list"
	"github.com/whaaaley/bloodhound/src/clean"
	"github.com/whaaaley/bloodhound/src/kinds"
	"github.com/whaaaley/bloodhound/src/models"
	"github.com/whaaaley/bloodhound/src/read"
)

const (
	few    = 10    // texts of the suite a piece has to stand in
	follow = 30000 // how far the weights may follow the texts
	lanes  = 8     // texts read at once, always as many, so that the sums stay the same
)

// tell gives both files of src/models: how a score becomes a share of LLMs, how sharp the models are told apart, their names and starts, then each piece with what it speaks for.
func tell(suite []list.Written, held []text) (head, pieces string, err error) {
	var learns, sharpens []list.Written
	for _, t := range suite {
		t.Body = clean.Text(t.Body)
		switch {
		case list.Measures(t.Topic):
		case list.Sharpens(t.Topic):
			sharpens = append(sharpens, t)
		default:
			learns = append(learns, t)
		}
	}
	slope, start := share(held)
	// What was learned from the rest says how sharp an answer may be, and only then does everything join.
	first, err := parse(separate(learns))
	if err != nil {
		return "", "", err
	}
	head, pieces = separate(append(learns, sharpens...))
	return fmt.Sprintf("%.4f\t%.4f\n%.2f\n", slope, start, sharpen(first, sharpens)) + head, pieces, nil
}

// share finds how sure a score makes it that an LLM wrote the text, both sides counted the same.
func share(texts []text) (slope, start float64) {
	scores, most := make([]float64, len(texts)), 0.0
	for i, t := range texts {
		one := read.Read(t.body)
		scores[i] = kinds.Score(one, kinds.Guess(one))
		most = max(most, math.Abs(scores[i]))
	}
	examples := make([]example, len(texts))
	for i, t := range texts {
		examples[i] = example{[]int{0}, []float64{scores[i] / most}, t.llm, t.counts}
	}
	weights, start := learn(examples, 1, 100)
	return weights[0] / most, start
}

// sharpen picks how sharp the answers may be: the one under which the true models were likeliest.
func sharpen(t table, texts []list.Written) float64 {
	speaks, who := make([][]float64, len(texts)), make([]int, len(texts))
	for i, one := range texts {
		speaks[i], who[i] = t.speak(one.Body), slices.Index(t.names, one.Model)
	}
	best, least := 1.0, math.Inf(1)
	for sharp := 0.3; sharp < 4; sharp += 0.05 {
		loss := 0.0
		for i := range texts {
			loss -= math.Log(models.Shares(speaks[i], sharp)[who[i]])
		}
		if loss < least {
			best, least = sharp, loss
		}
	}
	return best
}

// separate learns the weights and gives their lines: the models and their starts, and the pieces.
func separate(texts []list.Written) (head, pieces string) {
	var names []string
	in := map[string]int{}
	for _, t := range texts {
		names = append(names, t.Model)
		for _, kind := range marked(t.Body) {
			slices.Sort(kind)
			for _, piece := range slices.Compact(kind) {
				in[piece]++
			}
		}
	}
	slices.Sort(names)
	names = slices.Compact(names)
	maps.DeleteFunc(in, func(_ string, n int) bool { return n < few })
	found := slices.Sorted(maps.Keys(in))
	at, rare := map[string]int{}, map[string]float64{}
	for i, piece := range found {
		at[piece], rare[piece] = i, round(math.Log(float64(1+len(texts))/float64(1+in[piece]))+1)
	}
	examples, who := make([]example, len(texts)), make([]int, len(texts))
	for i, t := range texts {
		who[i] = slices.Index(names, t.Model)
		values := both(t.Body, func(piece string) float64 { return rare[piece] })
		for _, piece := range slices.Sorted(maps.Keys(values)) {
			examples[i].at = append(examples[i].at, at[piece])
			examples[i].values = append(examples[i].values, values[piece])
		}
	}
	weights := part(examples, who, len(found), len(names), follow)
	var file strings.Builder
	line := func(row []float64) {
		for i, w := range row {
			if i > 0 {
				file.WriteByte('\t')
			}
			fmt.Fprintf(&file, "%.2f", w)
		}
		file.WriteByte('\n')
	}
	line(weights[len(found)*len(names):])
	head = strings.Join(names, "\t") + "\n" + file.String()
	file.Reset()
	for i, piece := range found {
		fmt.Fprintf(&file, "%s\t%.2f\t", piece, rare[piece])
		line(weights[i*len(names) : (i+1)*len(names)])
	}
	return head, file.String()
}

// part is learn for more than two sides. The weights of a piece stand beside each other, one for each side, and the starts at the end.
func part(examples []example, who []int, size, sides int, trust float64) []float64 {
	count := make([]float64, sides)
	for _, side := range who {
		count[side]++
	}
	share := func(side int) float64 { return trust / (float64(sides) * count[side]) }
	now, last := make([]float64, (size+1)*sides), make([]float64, (size+1)*sides)
	point, slope := make([]float64, len(now)), make([]float64, len(now))
	// Each text's values have the length 1 for each of two kinds, and the start adds another 1.
	step, swing, before := 64/(1+trust*3/2), 1.0, math.Inf(1)
	for range 1000 {
		ahead := (swing - 1) / (swing + 2)
		loss := 0.0
		for i := range point {
			point[i] = now[i] + ahead*(now[i]-last[i])
			slope[i] = 0
			if i < size*sides {
				slope[i] = point[i]
				loss += point[i] * point[i] / 2
			}
		}
		losses, slopes := make([]float64, lanes), make([][]float64, lanes)
		var all sync.WaitGroup
		for lane := range lanes {
			all.Go(func() {
				slopes[lane] = make([]float64, len(now))
				for n := lane; n < len(examples); n += lanes {
					losses[lane] += pull(examples[n], who[n], share(who[n]), point, slopes[lane], sides)
				}
			})
		}
		all.Wait()
		for lane := range lanes {
			loss += losses[lane]
			for i, s := range slopes[lane] {
				slope[i] += s
			}
		}
		if loss > before {
			step, swing, before = step/2, 1, math.Inf(1)
			copy(last, now)
			continue
		}
		if before-loss < 1e-5*loss {
			break
		}
		before = loss
		copy(last, now)
		for i := range now {
			now[i] = point[i] - step*slope[i]
		}
		swing++
	}
	return now
}

// pull adds to the slope what one text asks for, and gives how badly the weights fit it.
func pull(e example, side int, share float64, weights, slope []float64, sides int) float64 {
	starts := len(weights) - sides
	speaks := slices.Clone(weights[starts:])
	for k, i := range e.at {
		for s, w := range weights[i*sides : (i+1)*sides] {
			speaks[s] += e.values[k] * w
		}
	}
	pulls := models.Shares(speaks, 1)
	loss := -share * math.Log(pulls[side])
	pulls[side]--
	for s := range pulls {
		pulls[s] *= share
		slope[starts+s] += pulls[s]
	}
	for k, i := range e.at {
		row := slope[i*sides : (i+1)*sides]
		for s, pull := range pulls {
			row[s] += pull * e.values[k]
		}
	}
	return loss
}
