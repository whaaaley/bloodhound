package main

import (
	"fmt"
	"os"

	"github.com/whaaaley/bloodhound/bench/yard"
)

// ask prints the texts that set the limit and those of tune and the suite as one JSON list, for a detector that isn't ours.
func ask(path string) error {
	limit, texts, err := load(path, "both")
	if err != nil {
		return err
	}
	in, err := question(bodies(limit, texts))
	if err != nil {
		return err
	}
	_, err = os.Stdout.Write(in)
	return err
}

// outside measures such a detector by its answers, a JSON list of scores in the same order, higher for an LLM.
func outside(path, file string) error {
	limit, texts, err := load(path, "both")
	if err != nil {
		return err
	}
	out, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	by, err := answers[float64](bodies(limit, texts), out)
	if err != nil {
		return err
	}
	d := func(s string) float64 { return by[s] }
	fmt.Print(table("both", append(yard.Measure(limit, texts, d), yard.Models(limit, texts, d)...)))
	return nil
}
