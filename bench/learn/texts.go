package main

import (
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
