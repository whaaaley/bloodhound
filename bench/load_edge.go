package main

import (
	"slices"

	"github.com/whaaaley/bloodhound/bench/list"
	"github.com/whaaaley/bloodhound/bench/yard"
)

// load reads the texts that set the limit, and those of one part. The suite is the part of its topics that nothing learned from, beside the people of tune.
func load(path, part string) (limit, texts []yard.Text, err error) {
	all, err := list.Load(path)
	if err != nil {
		return nil, nil, err
	}
	named := part
	if part == "suite" {
		named = "tune"
	}
	sets, rest := choose(all, named)
	if limit, err = open(path, sets); err != nil {
		return nil, nil, err
	}
	if texts, err = open(path, rest); err != nil || part != "suite" {
		return limit, texts, err
	}
	suite, err := list.Suite(path)
	texts = slices.DeleteFunc(texts, func(t yard.Text) bool { return t.AI })
	for _, t := range suite {
		if list.Measures(t.Topic) {
			texts = append(texts, yard.Text{Source: t.Topic, Model: t.Model, AI: true, Body: t.Body})
		}
	}
	return limit, texts, err
}

func open(path string, some []list.Text) ([]yard.Text, error) {
	texts := make([]yard.Text, len(some))
	for i, t := range some {
		body, err := list.Read(path, t)
		if err != nil {
			return nil, err
		}
		texts[i] = yard.Text{Source: t.Source, Model: t.Model, AI: t.Side == "ai", Body: body}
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
