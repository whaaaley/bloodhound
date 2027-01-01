package main

import (
	"fmt"
	"maps"
	"slices"

	"github.com/whaaaley/bloodhound/bench/list"
	"github.com/whaaaley/bloodhound/src/models"
)

// guess measures the list of models on the topics of the suite that nothing was learned from, and on tune, whose texts were asked for in other words.
func guess(path string) error {
	suite, err := list.Suite(path)
	if err != nil {
		return err
	}
	var held, people, other []named
	by := map[string][]named{}
	for _, t := range suite {
		if !list.Measures(t.Topic) {
			continue
		}
		one := named{t.Model, models.Guess(t.Body)}
		held, by[t.Model] = append(held, one), append(by[t.Model], one)
	}
	all, err := list.Load(path)
	if err != nil {
		return err
	}
	for _, t := range all {
		if t.Part != "tune" || t.Side == "ai" && by[t.Model] == nil {
			continue
		}
		body, err := list.Read(path, t)
		if err != nil {
			return err
		}
		if t.Side == "ai" {
			other = append(other, named{t.Model, models.Guess(body)})
		} else {
			people = append(people, named{models.People, models.Guess(body)})
		}
	}
	fmt.Println("| Texts | Count | First guess right | Maker right | Sure, 80% or more | Right when sure |\n| --- | ---: | ---: | ---: | ---: | ---: |")
	for _, model := range slices.Sorted(maps.Keys(by)) {
		fmt.Print(guesses(model, by[model]))
	}
	fmt.Print(guesses("every model", held), guesses("the same models on tune", other), guesses("people on tune", people))
	return nil
}
