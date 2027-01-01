// Learn writes the weights of a module from the half of build that modules learn from: go run ./bench/learn grams|letters|rhythm. For models it learns from the suite, and the other half of build says how sure a score is.
package main

import (
	"log"
	"os"
	"slices"

	"github.com/whaaaley/bloodhound/bench/list"
	"github.com/whaaaley/bloodhound/src/clean"
)

func main() {
	log.SetFlags(0)
	log.SetPrefix("learn: ")
	ways := map[string]func([]text) string{
		"grams":   func(texts []text) string { return weigh(texts, words, 1) },
		"letters": func(texts []text) string { return weigh(texts, runs, 0.4) },
		"rhythm":  beat,
	}
	if len(os.Args) == 2 && os.Args[1] == "pack" {
		if err := write(); err != nil {
			log.Fatal(err)
		}
		return
	}
	if len(os.Args) != 2 || ways[os.Args[1]] == nil && os.Args[1] != "models" {
		log.Fatal("usage: go run ./bench/learn grams|letters|rhythm|models|pack")
	}
	named := os.Args[1] == "models"
	all, err := list.Load(list.Path())
	if err != nil {
		log.Fatal(err)
	}
	var texts []text
	for _, t := range all {
		if !takes(t, named) {
			continue
		}
		body, err := list.Read(list.Path(), t)
		if err != nil {
			log.Fatal(err)
		}
		texts = append(texts, text{clean.Text(body), t.Side == "llm", 1})
	}
	suite, err := list.Suite(list.Path())
	if err != nil {
		log.Fatal(err)
	}
	files := map[string]string{}
	if named {
		if files["src/models/models.tsv"], files["src/models/weights.tsv"], err = tell(suite, texts); err != nil {
			log.Fatal(err)
		}
	} else {
		suite = slices.DeleteFunc(suite, func(t list.Written) bool { return list.Measures(t.Topic) })
		texts = append(texts, beside(suite, texts)...)
		files["src/modules/"+os.Args[1]+"/weights.tsv"] = ways[os.Args[1]](texts)
	}
	for path, file := range files {
		if err := os.WriteFile(path, []byte(file), 0o644); err != nil {
			log.Fatal(err)
		}
	}
	if err := write(); err != nil {
		log.Fatal(err)
	}
}
