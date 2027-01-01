package grams

import (
	"slices"
	"strings"
	"testing"
)

func TestSplitGivesWordsSignsAndPairs(t *testing.T) {
	got := Split("I don't, Kim_2 (ok)!")
	want := []string{"i", "don't", ",", "kim_2", "(", "ok", ")", "!", "i don't", "don't ,", ", kim_2", "kim_2 (", "( ok", "ok )", ") !"}
	if !slices.Equal(got, want) {
		t.Fatalf("got  %q\nwant %q", got, want)
	}
}

// Both were written for this test, and stand in no list of texts.
const (
	person = "Hi! I tried this on my old laptop (the one with the broken hinge) and it just didn't work... But hey, I think you're right about the cable, so I'll be getting a new one tomorrow. Thanks a lot!! This forum is really good, I should have asked here first. Will post again when it's all done; don't wait up."
	robot  = "Start by checking whether the cable is seated at both ends, since a loose connection often causes this. If it holds, test the port with another device before replacing anything. Each step rules out one cause, and the order matters because the cheapest fixes come first. Keep a note of what changes, so you can undo it. If nothing helps, the board itself is usually at fault."
)

func TestARobotScoresAboveAPerson(t *testing.T) {
	m := Module{}
	if a, b := m.Score(robot), m.Score(person); a <= b {
		t.Fatalf("the robot has %.2f and the person %.2f", a, b)
	}
}

func TestTheScoreDoesNotGrowWithTheLength(t *testing.T) {
	m := Module{}
	once, often := m.Score(robot), m.Score(strings.Repeat(robot+" ", 8))
	if d := once - often; d > 1 || d < -1 {
		t.Fatalf("once %.2f, eight times %.2f", once, often)
	}
}
