package main

import (
	"maps"
	"math"
	"slices"
	"strings"
	"unicode"
)

// words gives the words and signs of a text in small letters, then each two neighbors. Package read finds the same as keys.
func words(text string) []string {
	var one []string
	word := strings.Builder{}
	end := func() {
		if word.Len() > 0 {
			one = append(one, word.String())
			word.Reset()
		}
	}
	for _, r := range strings.ToLower(text) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '\'' && word.Len() > 0:
			word.WriteRune(r)
		case unicode.IsSpace(r):
			end()
		default:
			end()
			one = append(one, string(r))
		}
	}
	end()
	all := one
	for i := 1; i < len(one); i++ {
		all = append(all, one[i-1]+" "+one[i])
	}
	return all
}

// runs gives each run of two to four letters, with every gap as one space.
func runs(text string) []string {
	letters := []rune(strings.Join(strings.Fields(text), " "))
	var runs []string
	for size := 2; size <= 4; size++ {
		for i := size; i <= len(letters); i++ {
			runs = append(runs, string(letters[i-size:i]))
		}
	}
	return runs
}

// weighed weighs each piece of a text by how often it stands there and how rare it is elsewhere. All together have the length 1, so a long text counts no more than a short one.
func weighed(pieces []string, rare func(string) float64) map[string]float64 {
	values := map[string]float64{}
	for _, piece := range pieces {
		if rare(piece) > 0 {
			values[piece]++
		}
	}
	square := 0.0
	for _, piece := range slices.Sorted(maps.Keys(values)) {
		v := (1 + math.Log(values[piece])) * rare(piece)
		values[piece] = v
		square += v * v
	}
	for piece := range values {
		values[piece] /= math.Sqrt(square)
	}
	return values
}
