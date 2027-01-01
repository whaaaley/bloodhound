// Learn writes the weights of a module from the half of build that modules learn from: go run ./bench/learn grams|letters|rhythm. For models it learns from the suite, and the other half of build says how sure a score is.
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
	if len(os.Args) != 2 || ways[os.Args[1]] == nil && os.Args[1] != "models" {
		log.Fatal("usage: go run ./bench/learn grams|letters|rhythm|models")
	}
	named := os.Args[1] == "models"
	all, err := list.Load(list.Path())
	if err != nil {
		log.Fatal(err)
	}
	var texts []text
	for _, t := range all {
		if t.Part != "build" || list.Learns(t.Source) == named {
			continue
		}
		body, err := list.Read(list.Path(), t)
		if err != nil {
			log.Fatal(err)
		}
		texts = append(texts, text{clean.Text(body), t.Side == "ai", 1})
	}
	suite, err := list.Suite(list.Path())
	if err != nil {
		log.Fatal(err)
	}
	path, file := "src/modules/"+os.Args[1]+"/weights.tsv", ""
	if named {
		path, file = "src/models/weights.tsv", tell(suite, texts)
	} else {
		texts = append(texts, beside(suite, texts)...)
		file = ways[os.Args[1]](texts)
	}
	if err := os.WriteFile(path, []byte(file), 0o644); err != nil {
		log.Fatal(err)
	}
}

// beside gives the texts of the suite that modules may learn from. All together they count as much as the AI texts that are there already, so that neither way of asking a model drowns the other.
func beside(suite []list.Written, there []text) []text {
	var more []text
	for _, t := range suite {
		if !list.Measures(t.Topic) {
			more = append(more, text{clean.Text(t.Body), true, 0})
		}
	}
	ai := 0
	for _, t := range there {
		if t.ai {
			ai++
		}
	}
	for i := range more {
		more[i].counts = float64(ai) / float64(len(more))
	}
	return more
}
