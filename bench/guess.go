package main

import (
	"fmt"
	"strings"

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
