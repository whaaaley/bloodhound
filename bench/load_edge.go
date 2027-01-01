package main

import (
	"github.com/whaaaley/cant/bench/list"
	"github.com/whaaaley/cant/bench/yard"
)

// load reads the texts that set the limit, and those of one part.
func load(path, part string) (limit, texts []yard.Text, err error) {
	all, err := list.Load(path)
	if err != nil {
		return nil, nil, err
	}
	sets, rest := choose(all, part)
	if limit, err = open(path, sets); err != nil {
		return nil, nil, err
	}
	texts, err = open(path, rest)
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

func writer(folder string, texts []yard.Text) (yard.Rewriter, error) {
	all := bodies(texts)
	in, err := question(all)
	if err != nil {
		return nil, err
	}
	out, err := run(folder, "rewrite", in)
	if err != nil {
		return nil, err
	}
	by, err := answers[string](all, out)
	return func(s string) string { return by[s] }, err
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
