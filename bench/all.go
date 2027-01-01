package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/whaaaley/bloodhound/bench/yard"
)

// everything measures the texts of a part in every way at once: each detector by its own limit, then the kinds, the phrases and the models of bloodhound.
func everything(part string, limit, texts []yard.Text, by map[string]yard.Detector) string {
	var out strings.Builder
	for _, name := range slices.Sorted(maps.Keys(by)) {
		rows := append(yard.Measure(limit, texts, by[name]), yard.Models(limit, texts, by[name])...)
		fmt.Fprintf(&out, "%sranks right %.1f\n\n", table(name+", "+part, rows), yard.Ranks(texts, by[name]))
	}
	kinds := make([]told, len(texts))
	for i, t := range texts {
		kinds[i] = told{t.Body, t.Kind, t.LLM}
	}
	people := slices.DeleteFunc(slices.Clone(texts), func(t yard.Text) bool { return t.LLM })
	fmt.Fprintf(&out, "%s\n%s\n%s", byKind(kinds), byPhrase(kinds), guessed(texts, people))
	return out.String()
}

// tools reads what a program said of the texts: a list of scores for each detector it ran, higher for an LLM.
func tools(texts []string, out []byte) (map[string]yard.Detector, error) {
	var lists map[string]json.RawMessage
	if err := json.Unmarshal(out, &lists); err != nil {
		return nil, err
	}
	all := map[string]yard.Detector{}
	for name, list := range lists {
		by, err := answers[float64](texts, list)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		all[name] = func(s string) float64 { return by[s] }
	}
	return all, nil
}
