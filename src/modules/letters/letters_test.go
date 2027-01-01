package letters

import (
	"slices"
	"testing"
)

func TestSplitGivesEachRun(t *testing.T) {
	got := Split("Is\n it")
	want := []string{"Is", "s ", " i", "it", "Is ", "s i", " it", "Is i", "s it"}
	if !slices.Equal(got, want) {
		t.Fatalf("got  %q\nwant %q", got, want)
	}
}

// Both were written for this test, and stand in no list of texts.
const (
	person = "Ha, no idea tbh. My dad had one of these & he just hit it w/ a hammer till it worked!! I'd try that first... (kidding, sort of). Anyway if it's the older kind then yeah you'll need the big wrench, which nobody has."
	robot  = "The older model needs a larger wrench, which most hardware stores carry. Loosen the nut a quarter turn, check whether the seal moves, and continue only if it does. A hammer rarely helps, because the force lands on the housing rather than the joint."
)

func TestARobotScoresAboveAPerson(t *testing.T) {
	m := Module{}
	if a, b := m.Score(robot), m.Score(person); a <= b {
		t.Fatalf("the robot has %.2f and the person %.2f", a, b)
	}
}
