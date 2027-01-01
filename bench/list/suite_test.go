package list

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestNoTopicBothMeasuresAndSharpens(t *testing.T) {
	measures, sharpens := 0, 0
	for i := range 1000 {
		topic := fmt.Sprint("topic ", i)
		if Measures(topic) && Sharpens(topic) {
			t.Fatalf("%s does both", topic)
		}
		if Measures(topic) {
			measures++
		}
		if Sharpens(topic) {
			sharpens++
		}
	}
	if measures < 150 || measures > 250 || sharpens < 150 || sharpens > 250 {
		t.Errorf("%d measure and %d sharpen, of 1000", measures, sharpens)
	}
}

func TestSuiteNamesTheModelAndTheTopic(t *testing.T) {
	folder := t.TempDir()
	if err := os.MkdirAll(filepath.Join(folder, "suite", "gemini-4-neon-low"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "suite", "gemini-4-neon-low", "boats.txt"), []byte("It floats."), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := Suite(filepath.Join(folder, "texts.tsv"))
	if want := (Written{"gemini-4-neon", "boats", "It floats."}); err != nil || len(got) != 1 || got[0] != want {
		t.Errorf("got %v and %v, want %v", got, err, want)
	}
}
