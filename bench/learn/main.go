// Learn writes the weights of a module from the half of build that modules learn from: go run ./bench/learn grams
package main

import (
	"log"
	"os"

	"github.com/whaaaley/cant/bench/list"
)

func main() {
	log.SetFlags(0)
	log.SetPrefix("learn: ")
	if len(os.Args) != 2 || os.Args[1] != "grams" {
		log.Fatal("usage: go run ./bench/learn grams")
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
		texts = append(texts, text{body, t.Side == "ai"})
	}
	if err := os.WriteFile("src/modules/grams/weights.tsv", []byte(weigh(texts)), 0o644); err != nil {
		log.Fatal(err)
	}
}
