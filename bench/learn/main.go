// Learn writes the weights that bloodhound starts with: go run ./bench/learn grams|letters|rhythm|kinds|phrases|models. The modules come first, then the kinds, whose limits lie on what the modules say, then the models.
package main

import (
	"log"
	"os"

	"github.com/whaaaley/bloodhound/bench/list"
)

// ways gives the files that each run writes.
var ways = map[string]func(set) (map[string]string, error){
	"grams":   module("grams", func(texts []text) string { return weigh(texts, words, 1) }),
	"letters": module("letters", func(texts []text) string { return weigh(texts, runs, 0.4) }),
	"rhythm":  module("rhythm", beat),
	"kinds": func(s set) (map[string]string, error) {
		return map[string]string{"src/kinds/weights.tsv": sortOut(s.learns, s.others)}, nil
	},
	"phrases": func(s set) (map[string]string, error) {
		return map[string]string{"src/phrases/phrases.tsv": overused(s.told)}, nil
	},
	"models": func(s set) (map[string]string, error) {
		head, pieces, err := tell(s.suite, s.texts)
		return map[string]string{"src/models/models.tsv": head, "src/models/weights.tsv": pieces}, err
	},
	"pack": func(set) (map[string]string, error) { return nil, nil },
}

func module(name string, way func([]text) string) func(set) (map[string]string, error) {
	return func(s set) (map[string]string, error) {
		return map[string]string{"src/modules/" + name + "/weights.tsv": way(s.texts)}, nil
	}
}

func main() {
	log.SetFlags(0)
	log.SetPrefix("learn: ")
	if len(os.Args) != 2 || ways[os.Args[1]] == nil {
		log.Fatal("usage: go run ./bench/learn grams|letters|rhythm|kinds|phrases|models|pack")
	}
	check := func(err error) {
		if err != nil {
			log.Fatal(err)
		}
	}
	build, people, suite, err := files(list.Path())
	check(err)
	learned, err := ways[os.Args[1]](gather(build, people, suite, os.Args[1] == "models"))
	check(err)
	for path, file := range learned {
		check(os.WriteFile(path, []byte(file), 0o644))
	}
	check(write())
}
