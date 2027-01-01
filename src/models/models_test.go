package models

import (
	"slices"
	"testing"

	"github.com/whaaaley/bloodhound/src/read"
)

const text = "The boat is fixed, and it floats well. Fern painted the hull on Sunday, so give it two days to dry before you take it out."

func TestAllTogetherAreAHundred(t *testing.T) {
	for _, text := range []string{text, "Hello.", text + "\n\n# Boat\n\n- **One** — two\n"} {
		sum := 0
		for _, guess := range Guess(read.Read(text), 3) {
			sum += guess.Percent
		}
		if sum != 100 {
			t.Errorf("%q adds up to %d", text, sum)
		}
	}
}

func TestTheSurestStandsFirst(t *testing.T) {
	guesses := Guess(read.Read(text), 3)
	if !slices.IsSortedFunc(guesses, func(a, b Sure) int { return b.Percent - a.Percent }) {
		t.Errorf("out of order: %v", guesses)
	}
}

func TestEveryModelAndPeopleStandOnce(t *testing.T) {
	seen := map[string]int{}
	for _, guess := range Guess(read.Read(text), 3) {
		seen[guess.Model]++
	}
	for _, name := range []string{"people", "claude-opus-5-6", "gpt-6.2-sol", "gemini-4-neon"} {
		if seen[name] != 1 {
			t.Errorf("%s stands %d times", name, seen[name])
		}
	}
	if len(seen) != 14 {
		t.Errorf("%d names", len(seen))
	}
}

func TestTheSameTextGivesTheSameList(t *testing.T) {
	first := Guess(read.Read(text), 3)
	for range 20 {
		if again := Guess(read.Read(text), 3); !slices.Equal(first, again) {
			t.Fatalf("first %v, then %v", first, again)
		}
	}
}

func TestAnEmptyTextGetsNoList(t *testing.T) {
	if guesses := Guess(read.Read(" \n"), 3); len(guesses) != 0 {
		t.Errorf("an empty text was written by %v", guesses)
	}
}

func TestNothingIsEverCertain(t *testing.T) {
	for _, shares := range [][]float64{{1, 0, 0}, {0.996, 0.003, 0.001}, {0.999999, 0.000001, 0}} {
		got := percents([]string{"people", "a", "b"}, shares)
		if got[0] != (Sure{"people", 99}) || got[1].Percent != 1 || got[2].Percent != 0 {
			t.Errorf("%v became %v", shares, got)
		}
	}
}

func TestWhatIsLeftGoesToTheStrongest(t *testing.T) {
	got := percents([]string{"people", "a", "b", "c"}, []float64{0.999, 0.0001, 0.0008, 0.0001})
	if want := []Sure{{"people", 99}, {"b", 1}, {"a", 0}, {"c", 0}}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
