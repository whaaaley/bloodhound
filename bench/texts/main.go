// Texts checks the texts that bloodhound is measured on, as docs/texts.md says.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/whaaaley/bloodhound/bench/list"
)

func main() {
	path := flag.String("list", list.Path(), "the list")
	flag.Parse()
	if flag.NArg() != 1 || flag.Arg(0) != "check" && flag.Arg(0) != "counts" {
		fmt.Fprintln(os.Stderr, "usage: scripts/texts [--list <path>] check|counts")
		os.Exit(2)
	}
	texts, err := list.Load(*path)
	stop(err)
	read := func(text list.Text) (string, error) { return list.Read(*path, text) }
	if flag.Arg(0) == "counts" {
		bodies := make([]string, len(texts))
		for i, text := range texts {
			bodies[i], err = read(text)
			stop(err)
		}
		for _, line := range table(texts, bodies) {
			fmt.Println(line)
		}
		return
	}
	found := check(texts, read)
	// One false alarm in 100 can only be told from two where a side has many texts.
	found = append(found, few(texts, map[string]int{"people": 1000, "llm": 300})...)
	for _, reason := range found {
		fmt.Println(reason)
	}
	if len(found) > 0 {
		os.Exit(1)
	}
	for _, part := range parts {
		count := map[string]int{}
		for _, text := range texts {
			if text.Part == part {
				count[text.Side]++
			}
		}
		fmt.Printf("%-6s  %4d by people  %4d by llm\n", part, count["people"], count["llm"])
	}
}

func stop(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "texts:", err)
		os.Exit(2)
	}
}
