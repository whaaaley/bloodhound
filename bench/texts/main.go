// Texts checks the texts that cant and recant are measured on, as docs/texts.md says.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	home, err := os.UserHomeDir()
	stop(err)
	path := flag.String("list", filepath.Join(home, ".local/share/cant/texts.tsv"), "the list")
	flag.Parse()
	if flag.NArg() != 1 || flag.Arg(0) != "check" && flag.Arg(0) != "counts" {
		fmt.Fprintln(os.Stderr, "usage: scripts/texts [--list <path>] check|counts")
		os.Exit(2)
	}
	file, err := os.ReadFile(*path)
	stop(err)
	list, err := parse(string(file))
	stop(err)
	folder := filepath.Dir(*path)
	read := func(text Text) (string, error) {
		from := filepath.Join(folder, "texts")
		if text.Part == "sealed" || text.Part == "final" {
			from = folder + "-" + text.Part
		}
		body, err := os.ReadFile(filepath.Join(from, text.File))
		return string(body), err
	}
	if flag.Arg(0) == "counts" {
		bodies := make([]string, len(list))
		for i, text := range list {
			bodies[i], err = read(text)
			stop(err)
		}
		for _, line := range table(list, bodies) {
			fmt.Println(line)
		}
		return
	}
	found := check(list, read)
	// One false alarm in 100 can only be told from two where a side has many texts.
	found = append(found, few(list, map[string]int{"people": 1000, "ai": 300})...)
	for _, reason := range found {
		fmt.Println(reason)
	}
	if len(found) > 0 {
		os.Exit(1)
	}
	for _, part := range parts {
		count := map[string]int{}
		for _, text := range list {
			if text.Part == part {
				count[text.Side]++
			}
		}
		fmt.Printf("%-6s  %4d by people  %4d by ai\n", part, count["people"], count["ai"])
	}
}

func stop(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "texts:", err)
		os.Exit(2)
	}
}
