// Package rhythm scores how even a text's sentences and paragraphs are, and how often it uses each sign and ending.
package rhythm

import (
	_ "embed"
	"hash/maphash"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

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
	words := count(text)
	if words.all == 0 {
		return nil
	}
	all := float64(words.all)
	lengths, blocks := lengths(text)
	middle, spread := usual(lengths)
	block, blockSpread := usual(blocks)
	jump := 0.0
	for i := 1; i < len(lengths); i++ {
		jump += math.Abs(lengths[i]-lengths[i-1]) / float64(len(lengths)-1)
	}
	values := make([]float64, 0, len(Names))
	values = append(values, middle, spread, spread/middle, jump/middle, block, blockSpread/block, float64(words.different)/math.Pow(all, .8), float64(words.letters)/all, slices.Max(lengths)/middle, slices.Min(lengths)/middle)
	for _, sign := range signs {
		values = append(values, math.Sqrt(float64(strings.Count(text, sign))/all))
	}
	for _, n := range words.endings {
		values = append(values, math.Sqrt(float64(n)/all))
	}
	return values
}

// counted is what the words of a text are like: how many there are, their letters in bytes, how many differ, and how many have each ending.
type counted struct {
	all, letters, different int
	endings                 [8]int
}

// count takes letters and ' as words, in small letters.
func count(text string) counted {
	var c counted
	seen := make([]uint64, 0, len(text)/4)
	word := make([]byte, 0, 32)
	end := func() {
		if len(word) == 0 {
			return
		}
		c.all++
		c.letters += len(word)
		seen = append(seen, maphash.Bytes(seed, word))
		for i, ending := range endings {
			if len(word) >= len(ending) && string(word[len(word)-len(ending):]) == ending {
				c.endings[i]++
			}
		}
		word = word[:0]
	}
	for _, r := range text {
		if r < utf8.RuneSelf {
			if small := r | 0x20; small >= 'a' && small <= 'z' {
				word = append(word, byte(small))
			} else if r == '\'' {
				word = append(word, '\'')
			} else {
				end()
			}
			continue
		}
		if r = unicode.ToLower(r); unicode.IsLetter(r) {
			word = utf8.AppendRune(word, r)
		} else {
			end()
		}
	}
	end()
	slices.Sort(seen)
	c.different = len(slices.Compact(seen))
	return c
}

var seed = maphash.MakeSeed()

// lengths gives the words of each sentence and of each paragraph. A sentence ends with its sign or its paragraph.
func lengths(text string) (sentences, paragraphs []float64) {
	for block := range strings.SplitSeq(text, "\n\n") {
		words, open := 0.0, 0.0
		for word := range strings.FieldsSeq(block) {
			words, open = words+1, open+1
			if last := word[len(word)-1]; last == '.' || last == '!' || last == '?' {
				sentences, open = append(sentences, open), 0
			}
		}
		if open > 0 {
			sentences = append(sentences, open)
		}
		if words > 0 {
			paragraphs = append(paragraphs, words)
		}
	}
	return sentences, paragraphs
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
