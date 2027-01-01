package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/whaaaley/bloodhound/bench/yard"
	"github.com/whaaaley/bloodhound/src/kinds"
	"github.com/whaaaley/bloodhound/src/models"
	"github.com/whaaaley/bloodhound/src/read"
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

// guessed gives the table: each model of the suite, all of a maker, all of them, the same models on tune, and people.
func guessed(suite, tune []yard.Text) string {
	var held, other, people []named
	by, makers := map[string][]named{}, map[string][]named{}
	for _, t := range suite {
		if t.LLM {
			one := named{t.Model, namedBy(t.Body)}
			held, by[t.Model] = append(held, one), append(by[t.Model], one)
			makers[maker(t.Model)] = append(makers[maker(t.Model)], one)
		}
	}
	for _, t := range tune {
		if !t.LLM {
			people = append(people, named{models.People, namedBy(t.Body)})
		} else if by[t.Model] != nil {
			other = append(other, named{t.Model, namedBy(t.Body)})
		}
	}
	lines := "| Written by | Texts | First guess right | Maker right |\n| --- | ---: | ---: | ---: |\n"
	for _, model := range slices.Sorted(maps.Keys(by)) {
		lines += guesses(model, by[model])
	}
	for _, name := range slices.Sorted(maps.Keys(makers)) {
		lines += guesses("every "+name, makers[name])
	}
	lines += guesses("every model", held)
	if len(other) > 0 {
		lines += guesses("the same models on tune", other)
	}
	lines += guesses("people", people)
	return lines + "\n| Said, 80% sure or more | Texts | How sure | Right |\n| --- | ---: | ---: | ---: |\n" + said(slices.Concat(held, people))
}

// guesses gives one line of the first table: how often the first guess was right, and how often its maker was.
func guesses(name string, texts []named) string {
	first, makers := 0, 0
	for _, t := range texts {
		if len(t.guesses) == 0 {
			continue
		}
		if t.guesses[0].Model == t.writer {
			first++
		}
		if maker(t.guesses[0].Model) == maker(t.writer) {
			makers++
		}
	}
	return fmt.Sprintf("| %s | %d | %s | %s |\n", name, len(texts), share(first, len(texts)), share(makers, len(texts)))
}

// said gives the second table: what each maker's sure guesses claimed, beside how often they were right.
func said(texts []named) string {
	count, claimed, right := map[string]int{}, map[string]int{}, map[string]int{}
	for _, t := range texts {
		if len(t.guesses) == 0 || t.guesses[0].Percent < sure {
			continue
		}
		for _, name := range []string{maker(t.guesses[0].Model), "everything"} {
			count[name]++
			claimed[name] += t.guesses[0].Percent
			if t.guesses[0].Model == t.writer {
				right[name]++
			}
		}
	}
	lines := ""
	for _, name := range slices.Sorted(maps.Keys(count)) {
		lines += fmt.Sprintf("| %s | %d | %s | %s |\n", name, count[name], share(claimed[name], 100*count[name]), share(right[name], count[name]))
	}
	return lines
}

func share(part, whole int) string {
	if whole == 0 {
		return "-"
	}
	return fmt.Sprintf("%.1f%%", 100*float64(part)/float64(whole))
}

// namedBy names the models of a text as bloodhound does without --kind.
func namedBy(body string) []models.Sure {
	text := read.Read(body)
	return models.Guess(text, kinds.Score(text, kinds.Guess(text)))
}
