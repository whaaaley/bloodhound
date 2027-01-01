package main

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/whaaaley/bloodhound/src/phrases"
)

const (
	subjects = 10 // that LLMs used a phrase on
	often    = 8  // times as many LLM texts as people's
)

// told is a text by its topic, for counting phrases.
type told struct {
	topic, kind, body string
	llm               bool
}

// said is how many texts of each side have a phrase, and the topics LLMs used it on, by kind.
type said struct {
	llm, people int
	topics      map[string]map[string]bool
}

// overused gives the lines of src/phrases/phrases.tsv: each phrase that LLMs use far more often than people, and how many times as often.
// It has to stand in texts of two kinds, since what only one kind says is mostly its subject.
func overused(texts []told) string {
	count, llm, people := map[string]*said{}, 0, 0
	for _, t := range texts {
		if t.llm {
			llm++
		} else {
			people++
		}
		for phrase := range runsOfWords(t.body) {
			if count[phrase] == nil {
				count[phrase] = &said{topics: map[string]map[string]bool{}}
			}
			count[phrase].add(t)
		}
	}
	times := map[string]float64{}
	for phrase, s := range count {
		// One text more by people than were seen keeps a phrase that none wrote from being without end.
		n := float64(s.llm) / float64(llm) / (float64(s.people+1) / float64(people))
		if n >= often && s.wide() {
			times[phrase] = n
		}
	}
	var file strings.Builder
	for _, phrase := range slices.Sorted(maps.Keys(times)) {
		if !partOfOne(phrase, times, count) {
			fmt.Fprintf(&file, "%s\t%.0f\n", phrase, times[phrase])
		}
	}
	return file.String()
}

func (s *said) add(t told) {
	if !t.llm {
		s.people++
		return
	}
	s.llm++
	if s.topics[t.kind] == nil {
		s.topics[t.kind] = map[string]bool{}
	}
	s.topics[t.kind][t.topic] = true
}

// wide says whether enough topics have it, a fifth of them outside of the kind that has it most.
func (s *said) wide() bool {
	sizes := []int{}
	for _, topics := range s.topics {
		sizes = append(sizes, len(topics))
	}
	sum := 0
	for _, n := range sizes {
		sum += n
	}
	return sum >= subjects && 5*(sum-slices.MaxFunc(sizes, cmp.Compare)) >= sum
}

// partOfOne says whether a longer phrase of the list is what most of its texts say.
func partOfOne(phrase string, times map[string]float64, count map[string]*said) bool {
	for longer := range times {
		if len(longer) > len(phrase) && strings.Contains(" "+longer+" ", " "+phrase+" ") && 10*count[longer].llm >= 7*count[phrase].llm {
			return true
		}
	}
	return false
}

// runsOfWords gives each run of one to five words in a text once.
func runsOfWords(text string) map[string]bool {
	all, words := map[string]bool{}, phrases.Words(text)
	for i := range words {
		run := words[i].Text
		all[run] = true
		for _, next := range words[i+1 : min(len(words), i+phrases.Most)] {
			if !next.Follows {
				break
			}
			run += " " + next.Text
			all[run] = true
		}
	}
	return all
}
