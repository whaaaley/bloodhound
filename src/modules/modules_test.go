package modules

import "testing"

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
		if score := module.Score(""); score != 0 {
			t.Errorf("%s scores an empty text %v", module.Name(), score)
		}
	}
}
