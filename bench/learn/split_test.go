package main

import (
	"os"
	"slices"
	"testing"

	"github.com/whaaaley/bloodhound/src/read"
)

func TestSplitGivesWordsSignsAndPairs(t *testing.T) {
	got := words("I don't, Kim_2 (ok)!")
	want := []string{"i", "don't", ",", "kim_2", "(", "ok", ")", "!", "i don't", "don't ,", ", kim_2", "kim_2 (", "( ok", "ok )", ") !"}
	if !slices.Equal(got, want) {
		t.Fatalf("got  %q\nwant %q", got, want)
	}
}

func TestSplitGivesEachRun(t *testing.T) {
	got := runs("Is\n it")
	want := []string{"Is", "s ", " i", "it", "Is ", "s i", " it", "Is i", "s it"}
	if !slices.Equal(got, want) {
		t.Fatalf("got  %q\nwant %q", got, want)
	}
}

// odd holds what could part the two ways of cutting a text: signs, gaps of each kind, capitals and letters beyond ASCII.
const odd = "I don't, Kim_2 (ok)!  'Tis\ta caf\u00e9\u2014\u00c9T\u00c9 \u2003 na\u00efve \u4f60\u597d '' rock 'n' roll\n\n\u0130 x\u0301 \xff 50%"

func TestKeysFindWhatTheListsName(t *testing.T) {
	for _, text := range []string{odd, "", " ", "a", "a b", "'", "ab"} {
		for name, two := range map[string][2][]uint64{
			"words": {read.Words(nil, text), keys(wordMark, words(text))},
			"runs":  {read.Runs(nil, text), keys(runMark, runs(text))},
		} {
			slices.Sort(two[0])
			slices.Sort(two[1])
			if !slices.Equal(two[0], two[1]) {
				t.Errorf("%s of %q: %d keys, not the %d of the list", name, text, len(two[0]), len(two[1]))
			}
		}
	}
}

func keys(mark string, pieces []string) []uint64 {
	all := make([]uint64, len(pieces))
	for i, piece := range pieces {
		all[i] = key(mark + piece)
	}
	return all
}

func TestTheWeightsAreThoseOfTheLists(t *testing.T) {
	var lists [3]string
	for i, path := range []string{"grams", "letters"} {
		lists[i] = file(t, "../../src/modules/"+path+"/weights.tsv")
	}
	lists[2] = file(t, "../../src/models/weights.tsv")
	packed, err := pack(lists[0], lists[1], lists[2])
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(packed, read.Weights) {
		t.Error("src/read/weights.bin is old: go run ./bench/learn pack")
	}
}

func file(t *testing.T, path string) string {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}
