package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/whaaaley/cant/bench/yard"
)

func TestTheFinalPartOpensOnce(t *testing.T) {
	folder := t.TempDir()
	if err := os.WriteFile(filepath.Join(folder, "calls.tsv"), []byte("sealed\t2027-01-01\nfinal\t2027-01-02\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := look(filepath.Join(folder, "texts.tsv"), "final"); err == nil || !strings.Contains(err.Error(), "opened before") {
		t.Fatalf("got %v", err)
	}
}

func TestHalfOfTheSourcesSetTheLimit(t *testing.T) {
	n := 0
	for i := range 1000 {
		if learns(fmt.Sprintf("author-%d", i)) {
			n++
		}
	}
	if n < 450 || n > 550 {
		t.Fatalf("modules learn from %d of 1000 sources", n)
	}
}

func TestMoveNamesAModuleThatIsNowhere(t *testing.T) {
	if err := move(filepath.Join(t.TempDir(), "texts.tsv"), "nowhere"); err == nil || !strings.Contains(err.Error(), "nowhere") {
		t.Fatalf("got %v", err)
	}
}

func TestAgainstAnOlderVersionOnlyAFallCounts(t *testing.T) {
	won := yard.Verdict{Kept: true}
	even := yard.Verdict{Reasons: []string{"finds no more than before"}}
	worse := yard.Verdict{Reasons: []string{"finds less than before in rewritten texts"}}
	if v := merge([]yard.Verdict{won, even}, []string{"new", "old"}); !v.Kept {
		t.Fatalf("got %+v", v)
	}
	if v := merge([]yard.Verdict{won, worse}, []string{"new", "old"}); v.Kept || len(v.Reasons) != 1 || !strings.Contains(v.Reasons[0], "against old") {
		t.Fatalf("got %+v", v)
	}
}

func TestARoundNamesBothCommits(t *testing.T) {
	_, one := tell("cant", "grams", yard.Verdict{Kept: true}, "2027-01-01 10:00", "c1", "r1", "t1", 1)
	_, two := tell("recant", "tails", yard.Verdict{}, "2027-01-01 11:00", "r2", "c2", "t2", 1)
	file := strings.Join(one, "\t") + "\n" + strings.Join(two, "\t") + "\n"
	if got := strings.Join(met(file, "cant"), " "); got != "c1 c2" {
		t.Fatalf("cant: %s", got)
	}
	if got := strings.Join(met(file, "recant"), " "); got != "r1 r2" {
		t.Fatalf("recant: %s", got)
	}
}

func TestEachTextHasOneAnswer(t *testing.T) {
	by, err := answers[float64]([]string{"a", "b"}, []byte("[1, 0.5]"))
	if err != nil || by["a"] != 1 || by["b"] != 0.5 {
		t.Fatalf("got %v, %v", by, err)
	}
	if _, err := answers[float64]([]string{"a", "b"}, []byte("[1]")); err == nil {
		t.Fatal("a missing answer was taken")
	}
}

func TestTheOrderOfTheTextsTellsNothing(t *testing.T) {
	var ai, people []yard.Text
	for i := range 100 {
		ai = append(ai, yard.Text{AI: true, Body: fmt.Sprintf("machine %d", i)})
		people = append(people, yard.Text{Body: fmt.Sprintf("person %d", i)})
	}
	all := bodies(ai, people, ai)
	if len(all) != 200 {
		t.Fatalf("%d texts, want each once", len(all))
	}
	first := 0
	for _, s := range all[:100] {
		if strings.HasPrefix(s, "machine") {
			first++
		}
	}
	if first < 35 || first > 65 {
		t.Fatalf("%d of the first 100 are by AI", first)
	}
}

func TestACallThatFailsIsNotWrittenDown(t *testing.T) {
	folder := t.TempDir()
	if err := record(filepath.Join(folder, "texts.tsv"), "sealed", []string{"sealed", "now"}); err == nil {
		t.Fatal("a part without a list was shown")
	}
	if _, err := os.Stat(filepath.Join(folder, "calls.tsv")); !os.IsNotExist(err) {
		t.Fatalf("the call was written down: %v", err)
	}
}

func TestAReaderSeesTheSameTextsUntilTheyAreApproved(t *testing.T) {
	write := func(end string) []pair {
		var all []pair
		for i := range 200 {
			text := fmt.Sprintf("text %d", i)
			all = append(all, pair{text, text + end})
		}
		return all
	}
	first, other := parseReaders("seed\tone\n").pick(write("!")), parseReaders("seed\ttwo\n").pick(write("!"))
	if len(first) != 30 || first[0] == other[0] && first[1] == other[1] {
		t.Fatalf("%d pairs, and the seed changes nothing", len(first))
	}
	file := "seed\tone\n"
	seen := map[string]bool{}
	for _, p := range first {
		file += strings.Join(p.line(5), "\t") + "\n"
		seen[p.before] = true
	}
	// Recant leaves every text alone now, and the same ones are shown all the same.
	for _, p := range parseReaders(file).pick(write("")) {
		if !seen[p.before] {
			t.Fatalf("%s came instead", p.before)
		}
	}
	approved := parseReaders(file + "approved\t9\n")
	for _, p := range approved.pick(write("!")) {
		if seen[p.before] {
			t.Fatalf("%s is shown again after its approval", p.before)
		}
	}
	// Written again after the review began at 9, the texts were never read that way.
	late := file
	for _, p := range write("?") {
		if seen[p.before] {
			late += strings.Join(p.line(10), "\t") + "\n"
		}
	}
	late += "approved\t9\n"
	if again := parseReaders(late).pick(write("?")); len(again) != 30 || !seen[again[0].before] {
		t.Fatal("a writing that came after the review was approved with it")
	}
	if again := approved.pick(write("?")); len(again) != 30 || !seen[again[0].before] {
		t.Fatal("a text that is written in another way isn't read again")
	}
}
