// Package rhythm scores how even a text's sentences and paragraphs are, and how often it uses each sign and ending.
package rhythm

import (
	_ "embed"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode"

	"github.com/whaaaley/bloodhound/src/read"
)

var (
	signs   = strings.Split(`, ; : ( ) " ! ? - — . '`, " ")
	endings = strings.Fields("ing ly tion ed 's n't 'd 'll")
)

// Names are what Values gives, in its order.
var Names = slices.Concat(
	[]string{"sentence", "sentence spread", "sentence unevenness", "sentence jump", "paragraph", "paragraph unevenness", "different words", "word", "longest sentence", "shortest sentence"},
	signs, endings)

// Weight says what is usual for one value, and how much it speaks for an LLM to be above that.
type Weight struct{ Usual, Spread, Speaks float64 }

//go:embed weights.tsv
var file string

// load reads the weights once. The first line holds what a text that is usual in everything gets.
var load = sync.OnceValues(func() ([]Weight, float64) {
	head, rest, _ := strings.Cut(file, "\n")
	var weights []Weight
	for line := range strings.Lines(rest) {
		v := strings.Split(strings.TrimSpace(line), "\t")
		weights = append(weights, Weight{number(v[1]), number(v[2]), number(v[3])})
	}
	return weights, number(head)
})

// number reads what bench/learn wrote.
func number(s string) float64 {
	n, err := strconv.ParseFloat(s, 64)
	if err != nil {
		panic("weights.tsv: " + err.Error())
	}
	return n
}

// Module has its weights from go run ./bench/learn.
type Module struct{}

func (Module) Name() string { return "rhythm" }

func (Module) Score(text read.Text) float64 {
	values := Values(text.Plain)
	if values == nil {
		return 0
	}
	weights, sum := load()
	for i, w := range weights {
		sum += w.Speaks * Off(values[i], w.Usual, w.Spread)
	}
	return sum
}

// Off says how far a value is from the usual one. All of a text's together have at most the length 1, so that one strange value can't decide alone.
func Off(value, usual, spread float64) float64 {
	return min(max((value-usual)/spread/3, -1), 1) / math.Sqrt(float64(len(Names)))
}

// Values gives the numbers that Names names, or none for a text without words.
func Values(text string) []float64 {
	words := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !unicode.IsLetter(r) && r != '\'' })
	if len(words) == 0 {
		return nil
	}
	letters := 0.0
	for _, word := range words {
		letters += float64(len(word))
	}
	all := float64(len(words))
	lengths, blocks := sentences(text), paragraphs(text)
	middle, spread := usual(lengths)
	block, blockSpread := usual(blocks)
	jump := 0.0
	for i := 1; i < len(lengths); i++ {
		jump += math.Abs(lengths[i]-lengths[i-1]) / float64(len(lengths)-1)
	}
	values := []float64{middle, spread, spread / middle, jump / middle, block, blockSpread / block, different(words) / math.Pow(all, .8), letters / all, slices.Max(lengths) / middle, slices.Min(lengths) / middle}
	for _, sign := range signs {
		values = append(values, math.Sqrt(float64(strings.Count(text, sign))/all))
	}
	for _, ending := range endings {
		n := 0.0
		for _, word := range words {
			if strings.HasSuffix(word, ending) {
				n++
			}
		}
		values = append(values, math.Sqrt(n/all))
	}
	return values
}

func different(words []string) float64 {
	sorted := slices.Sorted(slices.Values(words))
	return float64(len(slices.Compact(sorted)))
}

// usual gives the middle of the numbers, and how far they are from it.
func usual(numbers []float64) (middle, spread float64) {
	n := float64(len(numbers))
	for _, v := range numbers {
		middle += v / n
	}
	for _, v := range numbers {
		spread += (v - middle) * (v - middle) / n
	}
	return middle, math.Sqrt(spread)
}

// paragraphs gives the words of each.
func paragraphs(text string) []float64 {
	var lengths []float64
	for block := range strings.SplitSeq(text, "\n\n") {
		if n := len(strings.Fields(block)); n > 0 {
			lengths = append(lengths, float64(n))
		}
	}
	return lengths
}

// sentences gives the words of each.
func sentences(text string) []float64 {
	var lengths []float64
	for block := range strings.SplitSeq(text, "\n\n") {
		n := 0.0
		for _, word := range strings.Fields(block) {
			n++
			if strings.ContainsAny(word[len(word)-1:], ".!?") {
				lengths, n = append(lengths, n), 0
			}
		}
		if n > 0 {
			lengths = append(lengths, n)
		}
	}
	return lengths
}
