package main

import (
	"fmt"

	"github.com/whaaaley/bloodhound/bench/list"
)

// kindsOf prints the table of the kinds.
func kindsOf(path string) error {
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
	fmt.Print(byKind(measuring(rest, bodies, suite, people)))
	return nil
}
