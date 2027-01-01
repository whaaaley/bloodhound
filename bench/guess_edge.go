package main

import "fmt"

// guess measures the list of models on the topics of the suite that nothing was learned from, and on tune, whose texts were asked for in other words.
func guess(path string) error {
	_, suite, err := load(path, "suite")
	if err != nil {
		return err
	}
	_, tune, err := load(path, "tune")
	if err != nil {
		return err
	}
	fmt.Print(guessed(suite, tune))
	return nil
}
