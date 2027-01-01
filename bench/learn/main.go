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
		write()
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
	write()
}

// write packs every list of weights into the file that bloodhound starts with.
func write() {
	var lists [3]string
	for i, path := range []string{"src/modules/grams/weights.tsv", "src/modules/letters/weights.tsv", "src/models/weights.tsv"} {
		file, err := os.ReadFile(path)
		if err != nil {
			log.Fatal(err)
		}
		lists[i] = string(file)
	}
	packed, err := pack(lists[0], lists[1], lists[2])
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("src/read/weights.bin", packed, 0o644); err != nil {
		log.Fatal(err)
	}
}

// takes says whether a text of build may be learned from: by the modules, or by what says how sure their score is. No topic that measures is taken, and no text serves both.
func takes(t list.Text, named bool) bool {
	return t.Part == "build" && list.Learns(t.Source) != named && !list.Measures(t.Topic)
}

// beside gives some texts of the suite. All together they count as much as the LLM texts that are there already, so that neither way of asking a model drowns the other.
func beside(suite []list.Written, there []text) []text {
	llm := 0
	for _, t := range there {
		if t.llm {
			llm++
		}
	}
	more := make([]text, len(suite))
	for i, t := range suite {
		more[i] = text{clean.Text(t.Body), true, float64(llm) / float64(len(suite))}
	}
	return more
}
