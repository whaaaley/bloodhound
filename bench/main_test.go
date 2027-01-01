package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/whaaaley/bloodhound/bench/yard"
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

func TestMoveNamesAModuleThatIsNowhere(t *testing.T) {
	if err := move(filepath.Join(t.TempDir(), "texts.tsv"), "nowhere"); err == nil || !strings.Contains(err.Error(), "nowhere") {
		t.Fatalf("got %v", err)
	}
}

func TestARoundNamesWhatItMeasured(t *testing.T) {
	said, columns := tell("grams", yard.Verdict{Reasons: []string{"finds no more than before"}}, "2027-01-01 10:00", "c1", "t1")
	if got := strings.Join(columns, "|"); got != "2027-01-01 10:00|grams|out|0.0|0.0|0.0|c1|t1|finds no more than before" {
		t.Fatalf("got %s", got)
	}
	if !strings.Contains(said, "finds no more") {
		t.Fatalf("got %s", said)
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
