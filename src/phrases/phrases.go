// Package phrases finds the phrases in a text that LLMs write far more often than people.
package phrases

import (
	_ "embed"
	"strconv"
	"strings"
	"sync"
)

// Most is how many words the longest phrase of the list has.
const Most = 5

// Found is a phrase where it stands in a text. Times is how many times as many LLM texts have it as people's.
type Found struct {
	Line   int     `json:"line"`
	Column int     `json:"column"`
	Phrase string  `json:"phrase"`
	Times  float64 `json:"times"`
}

//go:embed phrases.tsv
var file string

var listed = sync.OnceValue(func() map[string]float64 {
	list := make(map[string]float64, strings.Count(file, "\n"))
	for line := range strings.Lines(file) {
		phrase, times, _ := strings.Cut(strings.TrimSpace(line), "\t")
		n, err := strconv.ParseFloat(times, 64)
		if err != nil {
			panic("phrases.tsv: " + err.Error())
		}
		list[phrase] = n
	}
	return list
})

// Find gives the phrases of the list in the order they stand in.
func Find(text string) []Found { return find(text, listed()) }

// find takes the longest phrase at each word, and goes on behind it.
func find(text string, list map[string]float64) []Found {
	words := Words(text)
	var all []Found
	for i := 0; i < len(words); {
		phrase, times, size := longest(words[i:], list)
		if size == 0 {
			i++
			continue
		}
		all = append(all, Found{words[i].Line, words[i].Column, phrase, times})
		i += size
	}
	return all
}

func longest(words []Word, list map[string]float64) (phrase string, times float64, size int) {
	said := ""
	for n, word := range words[:min(Most, len(words))] {
		if n > 0 && !word.Follows {
			break
		}
		said = strings.TrimPrefix(said+" "+word.Text, " ")
		if t, ok := list[said]; ok {
			phrase, times, size = said, t, n+1
		}
	}
	return phrase, times, size
}
