package main

import (
	"fmt"
	"testing"

	"github.com/whaaaley/bloodhound/bench/list"
	"github.com/whaaaley/bloodhound/src/models"
)

// made are texts by three made-up models, each with a word of its own among the same others.
func made(from, to int) []list.Written {
	var all []list.Written
	for i := from; i < to; i++ {
		for model, word := range map[string]string{"a-1": "quite", "b-1": "rather", "c-1": "fairly"} {
			all = append(all, list.Written{Model: model, Topic: fmt.Sprint(i), Body: fmt.Sprintf("The boat number %d is %s slow and the sea is calm.", i%7, word)})
		}
	}
	return all
}

func TestSeparateTellsTheModelsApart(t *testing.T) {
	table := models.Read("1\t0\n1\n" + separate(made(0, 40)))
	for _, text := range made(40, 50) {
		shares := models.Shares(table.Speak(text.Body), 1)
		for i, share := range shares {
			if (table.Names[i] == text.Model) != (share > 0.5) {
				t.Errorf("a text by %s gives %s %.2f", text.Model, table.Names[i], share)
			}
		}
	}
}

func TestSeparateIsTheSameEachTime(t *testing.T) {
	texts := made(0, 30)
	if first, again := separate(texts), separate(texts); first != again {
		t.Error("the same texts gave other weights")
	}
}

func TestSharpenTrustsWhatIsRightAndDoubtsWhatIsWrong(t *testing.T) {
	table := models.Read("1\t0\n1\n" + separate(made(0, 40)))
	right, wrong := made(40, 50), made(40, 50)
	for i := range wrong {
		wrong[i].Model = map[string]string{"a-1": "b-1", "b-1": "c-1", "c-1": "a-1"}[wrong[i].Model]
	}
	if r, w := sharpen(table, right), sharpen(table, wrong); r <= w {
		t.Errorf("right answers got %.2f, wrong ones %.2f", r, w)
	}
}
