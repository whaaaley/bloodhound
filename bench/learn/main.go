// Learn writes the weights of a module from the half of build that modules learn from: go run ./bench/learn grams|letters|rhythm
package main

import (
	"log"
	"os"

	"github.com/whaaaley/bloodhound/bench/list"
	"github.com/whaaaley/bloodhound/src/clean"
	"github.com/whaaaley/bloodhound/src/modules/grams"
	"github.com/whaaaley/bloodhound/src/modules/letters"
)

func main() {
	log.SetFlags(0)
	log.SetPrefix("learn: ")
	ways := map[string]func([]text) string{
		"grams":   func(texts []text) string { return weigh(texts, grams.Split, 1) },
		"letters": func(texts []text) string { return weigh(texts, letters.Split, 0.4) },
		"rhythm":  beat,
	}
	if len(os.Args) != 2 || ways[os.Args[1]] == nil {
		log.Fatal("usage: go run ./bench/learn grams|letters|rhythm")
	}
	all, err := list.Load(list.Path())
	if err != nil {
		log.Fatal(err)
	}
	var texts []text
	for _, t := range all {
		if t.Part != "build" || !list.Learns(t.Source) {
			continue
		}
		body, err := list.Read(list.Path(), t)
		if err != nil {
			log.Fatal(err)
		}
		texts = append(texts, text{clean.Text(body), t.Side == "ai"})
	}
	if err := os.WriteFile("src/modules/"+os.Args[1]+"/weights.tsv", []byte(ways[os.Args[1]](texts)), 0o644); err != nil {
		log.Fatal(err)
	}
}
