package main

import (
	"fmt"

	"github.com/whaaaley/bloodhound/bench/list"
)

// unseen prints what one way says of the texts nothing was learned from.
func unseen(path string, says func([]told) string) error {
	all, err := list.Load(path)
	if err != nil {
		return err
	}
	_, rest := choose(all, "tune")
	bodies := make([]string, len(rest))
	for i, t := range rest {
		if bodies[i], err = list.Read(path, t); err != nil {
			return err
		}
	}
	suite, err := list.Suite(path)
	if err != nil {
		return err
	}
	people, err := list.Limits(path)
	if err != nil {
		return err
	}
	fmt.Print(says(measuring(rest, bodies, suite, people)))
	return nil
}
