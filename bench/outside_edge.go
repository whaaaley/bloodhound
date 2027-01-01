package main

import (
	"fmt"
	"os"

	"github.com/whaaaley/bloodhound/bench/yard"
)

// ask prints the texts that set the limit and those of tune as one JSON list, for a detector that isn't ours.
func ask(path string) error {
	limit, tune, err := load(path, "tune")
	if err != nil {
		return err
	}
	in, err := question(bodies(limit, tune))
	if err != nil {
		return err
	}
	_, err = os.Stdout.Write(in)
	return err
}

// outside measures such a detector by its answers, a JSON list of scores in the same order, higher for AI.
func outside(path, file string) error {
	limit, tune, err := load(path, "tune")
	if err != nil {
		return err
	}
	out, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	by, err := answers[float64](bodies(limit, tune), out)
	if err != nil {
		return err
	}
	d := func(s string) float64 { return by[s] }
	fmt.Print(table("tune", append(yard.Measure(limit, tune, d), yard.Models(limit, tune, d)...)))
	return nil
}
