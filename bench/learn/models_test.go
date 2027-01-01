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
	table, err := parse(separate(made(0, 40)))
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range made(40, 50) {
		shares := models.Shares(table.speak(text.Body), 1)
		for i, share := range shares {
			if (table.names[i] == text.Model) != (share > 0.5) {
				t.Errorf("a text by %s gives %s %.2f", text.Model, table.names[i], share)
			}
		}
	}
}

func TestSeparateIsTheSameEachTime(t *testing.T) {
	texts := made(0, 30)
	_, first := separate(texts)
	if _, again := separate(texts); first != again {
		t.Error("the same texts gave other weights")
	}
}

func TestSharpenTrustsWhatIsRightAndDoubtsWhatIsWrong(t *testing.T) {
	table, err := parse(separate(made(0, 40)))
	if err != nil {
		t.Fatal(err)
	}
	right, wrong := made(40, 50), made(40, 50)
	for i := range wrong {
		wrong[i].Model = map[string]string{"a-1": "b-1", "b-1": "c-1", "c-1": "a-1"}[wrong[i].Model]
	}
	if r, w := sharpen(table, right), sharpen(table, wrong); r <= w {
		t.Errorf("right answers got %.2f, wrong ones %.2f", r, w)
	}
}

func TestNothingLearnsFromATopicThatMeasures(t *testing.T) {
	measures, learned := 0, 0
	for i := range 2000 {
		topic, source := fmt.Sprint("topic ", i), fmt.Sprint("source ", i)
		text := list.Text{Part: "build", Topic: topic, Source: source}
		module, sure := takes(text, false), takes(text, true)
		if list.Measures(topic) {
			measures++
			if module || sure {
				t.Fatalf("%s measures and is learned from", topic)
			}
		}
		// What says how sure a score is has to be new to the modules that give it.
		if module && sure {
			t.Fatalf("%s teaches a module and says how sure it is", topic)
		}
		if module || sure {
			learned++
		}
	}
	if measures == 0 || learned == 0 {
		t.Errorf("%d measure, %d are learned from", measures, learned)
	}
}

func TestBesideCountsAsMuchAsWhatIsThere(t *testing.T) {
	there := []text{{"a", true, 1}, {"b", true, 1}, {"c", false, 1}}
	sum := 0.0
	for _, one := range beside([]list.Written{{Body: "d"}, {Body: "e"}, {Body: "f"}, {Body: "g"}}, there) {
		sum += one.counts
	}
	if sum != 2 {
		t.Errorf("the suite counts %v beside 2", sum)
	}
}
