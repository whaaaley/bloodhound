package main

import (
	"fmt"
	"strings"

	"github.com/whaaaley/bloodhound/src/phrases"
)

// rates is how often a phrase, or any phrase, stands in the texts of each side.
type rates struct{ llm, people int }

// byPhrase says how phrases of the list hold up in texts that it wasn't counted from.
func byPhrase(texts []told) string {
	var size, words, hits, marked rates
	seen := map[string]*rates{}
	for _, t := range texts {
		found, in := phrases.Find(t.body), map[string]bool{}
		for _, f := range found {
			in[f.Phrase] = true
		}
		count(&size, t.llm, 1)
		count(&words, t.llm, len(phrases.Words(t.body)))
		count(&hits, t.llm, len(found))
		count(&marked, t.llm, min(1, len(found)))
		for phrase := range in {
			if seen[phrase] == nil {
				seen[phrase] = &rates{}
			}
			count(seen[phrase], t.llm, 1)
		}
	}
	more, twice, often := 0, 0, 0
	for _, r := range seen {
		// Without a division, since people may never have used one.
		llm, people := r.llm*size.people, r.people*size.llm
		more += one(llm > people)
		twice += one(llm >= 2*people)
		often += one(llm >= 8*people)
	}
	var out strings.Builder
	fmt.Fprintf(&out, "%d texts by LLMs, %d by people\n", size.llm, size.people)
	fmt.Fprintf(&out, "phrases in 1,000 words   %5.2f  %5.2f\n", per(hits.llm, words.llm, 1000), per(hits.people, words.people, 1000))
	fmt.Fprintf(&out, "of 100 texts, with one   %5.1f  %5.1f\n", per(marked.llm, size.llm, 100), per(marked.people, size.people, 100))
	fmt.Fprintf(&out, "phrases seen %d, LLMs use %d more often, %d twice as often, %d eight times as often\n", len(seen), more, twice, often)
	return out.String()
}

func count(r *rates, llm bool, n int) {
	if llm {
		r.llm += n
		return
	}
	r.people += n
}

func per(part, whole, of int) float64 { return float64(of) * float64(part) / float64(max(1, whole)) }

func one(is bool) int {
	if is {
		return 1
	}
	return 0
}
