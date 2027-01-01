package main

import (
	"github.com/whaaaley/bloodhound/bench/list"
	"github.com/whaaaley/bloodhound/bench/yard"
)

// load reads the texts that set the limit, and those of one part: a part of the list, the suite beside the people of tune, or both, tune and the suite together. Of the suite it takes the topics that nothing learned from.
func load(path, part string) (limit, texts []yard.Text, err error) {
	all, err := list.Load(path)
	if err != nil {
		return nil, nil, err
	}
	sets, rest := choose(all, part)
	if limit, err = open(path, sets); err != nil {
		return nil, nil, err
	}
	if texts, err = open(path, rest); err != nil {
		return nil, nil, err
	}
	if part != "suite" && part != "both" {
		return limit, texts, nil
	}
	suite, err := list.Suite(path)
	return limit, append(texts, measures(suite)...), err
}

func open(path string, some []list.Text) ([]yard.Text, error) {
	texts := make([]yard.Text, len(some))
	for i, t := range some {
		body, err := list.Read(path, t)
		if err != nil {
			return nil, err
		}
		texts[i] = yard.Text{Source: t.Source, Model: t.Model, Kind: list.Kind(t.Kind), LLM: t.Side == "llm", Body: body}
	}
	return texts, nil
}

func reader(folder string, sets ...[]yard.Text) (yard.Detector, error) {
	all := bodies(sets...)
	in, err := question(all)
	if err != nil {
		return nil, err
	}
	out, err := run(folder, "score", in)
	if err != nil {
		return nil, err
	}
	by, err := answers[float64](all, out)
	return func(s string) float64 { return by[s] }, err
}
