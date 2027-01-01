package models

import (
	"slices"
	"testing"
)

const text = "The boat is fixed, and it floats well. Fern painted the hull on Sunday, so give it two days to dry before you take it out."

func TestAllTogetherAreAHundred(t *testing.T) {
	for _, text := range []string{text, "Hello.", text + "\n\n# Boat\n\n- **One** — two\n"} {
		sum := 0
		for _, guess := range Guess(text) {
			sum += guess.Percent
		}
		if sum != 100 {
			t.Errorf("%q adds up to %d", text, sum)
		}
	}
}

func TestTheSurestStandsFirst(t *testing.T) {
	guesses := Guess(text)
	if !slices.IsSortedFunc(guesses, func(a, b Sure) int { return b.Percent - a.Percent }) {
		t.Errorf("out of order: %v", guesses)
	}
}

func TestEveryModelAndPeopleStandOnce(t *testing.T) {
	seen := map[string]int{}
	for _, guess := range Guess(text) {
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
	first := Guess(text)
	for range 20 {
		if again := Guess(text); !slices.Equal(first, again) {
			t.Fatalf("first %v, then %v", first, again)
		}
	}
}

func TestAnEmptyTextGetsNoList(t *testing.T) {
	if guesses := Guess(" \n"); len(guesses) != 0 {
		t.Errorf("an empty text was written by %v", guesses)
	}
}
