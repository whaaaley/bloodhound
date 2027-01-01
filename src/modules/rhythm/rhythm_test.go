package rhythm

import (
	"slices"
	"strings"
	"testing"

	"github.com/whaaaley/bloodhound/src/read"
)

func TestSentencesEndAtASignOrAnEmptyLine(t *testing.T) {
	got, _ := lengths("One two. Three v1.2 four! A title\n\nFive?")
	if want := []float64{2, 3, 2, 1}; !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestEachValueHasAName(t *testing.T) {
	for _, text := range []string{"Hi", "Hi...", "A long one. Short!\n\nAnother, with (signs)."} {
		if values := Values(text); len(values) != len(Names) {
			t.Fatalf("%q has %d values for %d names", text, len(values), len(Names))
		}
	}
}

// Both were written for this test, and stand in no list of texts.
const (
	person = "Ok so. I had this exact thing with the blue one (not the red!) and honestly? It went away after I left it in the garage for like three weeks without touching it, which I know isn't an answer... but still. Worth a shot!! Good luck.\n\nEdit: forgot to say, mine was the 2009 model"
	robot  = "The cable is the most likely cause, and it is also the cheapest part to test. Swap it for one that works, then turn the machine on again. If the light stays off, look at the plug and the socket next.\n\nA loose plug can look like a dead machine, so press it in firmly. Keep the old cable until you are sure, because the fault may lie in the socket."
)

func TestARobotScoresAboveAPerson(t *testing.T) {
	m := Module{}
	if a, b := m.Score(read.Read(robot)), m.Score(read.Read(person)); a <= b {
		t.Fatalf("the robot has %.2f and the person %.2f", a, b)
	}
}

func TestATextWithoutWordsScoresNothing(t *testing.T) {
	if got := (Module{}).Score(read.Read(strings.Repeat(". ", 9))); got != 0 {
		t.Fatalf("got %v", got)
	}
}
