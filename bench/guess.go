package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/whaaaley/bloodhound/bench/yard"
	"github.com/whaaaley/bloodhound/src/models"
)

// named is a text whose writer is known, and the list bloodhound gave it.
type named struct {
	writer  string
	guesses []models.Sure
}

// sure is from how many percent on an answer counts as sure.
const sure = 80

// maker is the first part of a model's name, such as claude.
func maker(model string) string {
	name, _, _ := strings.Cut(model, "-")
	return name
}

// guessed gives the table: each model of the suite, all of them, the same models on tune, and people.
func guessed(suite, tune []yard.Text) string {
	var held, other, people []named
	by := map[string][]named{}
	for _, t := range suite {
		if t.AI {
			one := named{t.Model, models.Guess(t.Body)}
			held, by[t.Model] = append(held, one), append(by[t.Model], one)
		}
	}
	for _, t := range tune {
		if !t.AI {
			people = append(people, named{models.People, models.Guess(t.Body)})
		} else if by[t.Model] != nil {
			other = append(other, named{t.Model, models.Guess(t.Body)})
		}
	}
	said := "| Texts | Count | First guess right | Maker right | Sure, 80% or more | Right when sure |\n| --- | ---: | ---: | ---: | ---: | ---: |\n"
	for _, model := range slices.Sorted(maps.Keys(by)) {
		said += guesses(model, by[model])
	}
	return said + guesses("every model", held) + guesses("the same models on tune", other) + guesses("people on tune", people)
}

// guesses gives one line of the table: how often the first guess was right, its maker was, and a sure one was.
func guesses(name string, texts []named) string {
	first, makers, often, right := 0, 0, 0, 0
	for _, t := range texts {
		if len(t.guesses) == 0 {
			continue
		}
		top := t.guesses[0]
		hit := top.Model == t.writer
		if hit {
			first++
		}
		if maker(top.Model) == maker(t.writer) {
			makers++
		}
		if top.Percent < sure {
			continue
		}
		often++
		if hit {
			right++
		}
	}
	return fmt.Sprintf("| %s | %d | %s | %s | %d | %s |\n", name, len(texts), share(first, len(texts)), share(makers, len(texts)), often, share(right, often))
}

func share(part, whole int) string {
	if whole == 0 {
		return "-"
	}
	return fmt.Sprintf("%.1f%%", 100*float64(part)/float64(whole))
}
