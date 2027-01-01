package modules

import (
	"testing"

	"github.com/whaaaley/bloodhound/src/read"
)

func TestEachModuleHasANameOfItsOwn(t *testing.T) {
	seen := map[string]bool{}
	for _, module := range All() {
		if name := module.Name(); name == "" || seen[name] {
			t.Errorf("%q is empty or stands twice", name)
		} else {
			seen[name] = true
		}
	}
}

func TestNoModuleTellsFromAnEmptyText(t *testing.T) {
	for _, module := range All() {
		if score := module.Score(read.Read("")); score != 0 {
			t.Errorf("%s scores an empty text %v", module.Name(), score)
		}
	}
}

func TestTheSameTextInAnotherLookScoresTheSame(t *testing.T) {
	plain := "# Boat\n\nIt's fine, and the docs say \"go\". It floats well.\n"
	dressed := "<h1></h1>\n\n![CI](a.svg)\n\nBoat\n====\n\nIt’s fine, and [the docs](https://a.b) say “go”.\nIt floats well."
	if a, b := Score(read.Read(plain)), Score(read.Read(dressed)); a != b {
		t.Fatalf("plain %v, dressed %v", a, b)
	}
}
