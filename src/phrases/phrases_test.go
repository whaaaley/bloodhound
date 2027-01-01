package phrases

import (
	"slices"
	"testing"
)

var list = map[string]float64{"a few things": 20, "few things": 9, "it's worth": 12, "lives in": 14}

func TestEachPhraseIsFoundWhereItStands(t *testing.T) {
	for _, test := range []struct {
		name, text string
		want       []Found
	}{
		{"on its line and column", "Hello.\n\nThe file lives in here.", []Found{{3, 10, "lives in", 14}}},
		{"the longest alone", "Check a few things.", []Found{{1, 7, "a few things", 20}}},
		{"over a line's end", "It lives\nin a folder.", []Found{{1, 4, "lives in", 14}}},
		{"in capitals and with a curly sign", "It’s worth it.", []Found{{1, 1, "it's worth", 12}}},
		{"not over a comma", "He lives, in short.", nil},
		{"not over an empty line", "He lives\n\nin a house.", nil},
		{"not inside other words", "She outlives ink.", nil},
		{"not in code", "```\nlives in\n```\nand `lives in` too", nil},
		{"behind letters beyond ASCII", "Ärger lives in it.", []Found{{1, 7, "lives in", 14}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := find(test.text, list); !slices.Equal(got, test.want) {
				t.Errorf("found %v, not %v", got, test.want)
			}
		})
	}
}

func TestTheListHoldsWhatPeopleHardlyWrite(t *testing.T) {
	if got := Find("A few things to check that it works."); len(got) == 0 {
		t.Error("found nothing")
	}
}
