package main

import (
	"slices"

	"github.com/whaaaley/bloodhound/bench/list"
	"github.com/whaaaley/bloodhound/src/clean"
)

// takes says whether a text of build may be learned from: by the modules, or by what says how sure their score is. No topic that measures is taken, and no text serves both.
func takes(t list.Text, named bool) bool {
	return t.Part == "build" && list.Learns(t.Source) != named && !list.Measures(t.Topic)
}

// beside gives some texts of the suite. All together they count as much as the LLM texts that are there already, so that neither way of asking a model drowns the other.
func beside(suite []list.Written, there []text) []text {
	llm := 0
	for _, t := range there {
		if t.llm {
			llm++
		}
	}
	more := make([]text, len(suite))
	for i, t := range suite {
		more[i] = text{clean.Text(t.Body), true, float64(llm) / float64(len(suite))}
	}
	return more
}

// found is a text of the list with what stands in it.
type found struct {
	list.Text
	body string
}

// set is what one run learns from.
type set struct {
	texts          []text // for the modules, or for how sure a score is
	learns, others []sorted
	suite          []list.Written
	told           []told // for the phrases, as they were written
}

// gather sorts the texts by what they are for. Named says that the models are learned, which takes the other half of build.
func gather(build []found, people, suite []list.Written, named bool) set {
	var s set
	for _, t := range build {
		one := sorted{clean.Text(t.body), list.Kind(t.Kind), t.Side == "llm"}
		if !list.Measures(t.Topic) {
			s.told = append(s.told, told{t.Topic, one.kind, t.body, one.llm})
		}
		if takes(t.Text, true) {
			s.others = append(s.others, one)
		} else if takes(t.Text, false) {
			s.learns = append(s.learns, one)
		}
		if takes(t.Text, named) {
			s.texts = append(s.texts, text{one.body, one.llm, 1})
		}
	}
	for _, t := range people {
		one := sorted{clean.Text(t.Body), list.Kind(t.Topic), false}
		if list.RoleOf(t.Topic) != list.Checks {
			s.told = append(s.told, told{t.Topic, one.kind, t.Body, false})
		}
		switch list.RoleOf(t.Topic) {
		case list.Teaches:
			s.learns = append(s.learns, one)
			if !named {
				s.texts = append(s.texts, text{one.body, false, 1})
			}
		case list.Sets:
			s.others = append(s.others, one)
		case list.Checks:
		}
	}
	if s.suite = suite; named {
		return s
	}
	s.suite = slices.DeleteFunc(suite, func(t list.Written) bool { return list.Measures(t.Topic) })
	for _, t := range s.suite {
		s.learns = append(s.learns, sorted{clean.Text(t.Body), list.Kind(t.Topic), true})
		s.told = append(s.told, told{t.Topic, list.Kind(t.Topic), t.Body, true})
	}
	s.texts = append(s.texts, beside(s.suite, s.texts)...)
	return s
}
