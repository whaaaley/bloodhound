package main

import (
	"crypto/sha256"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/whaaaley/bloodhound/bench/list"
)

var (
	parts = []string{"build", "tune", "sealed", "final"}
	sides = []string{"people", "llm"}
)

// check returns a line for each reason to refuse the texts. Read gives a text's file.
func check(texts []list.Text, read func(list.Text) (string, error)) []string {
	if len(texts) == 0 {
		return []string{"the list is empty"}
	}
	bodies := make([]string, len(texts))
	found := append(twoParts(texts), alone(texts)...)
	first := map[string]string{}
	for i, text := range texts {
		found = append(found, line(text)...)
		body, err := read(text)
		if err != nil {
			found = append(found, fmt.Sprintf("%s: %v", text.File, err))
			continue
		}
		bodies[i] = body
		sum := fmt.Sprintf("%x", sha256.Sum256([]byte(body)))
		if sum != text.SHA256 {
			found = append(found, text.File+" is not the file the list names")
		}
		if n := len(strings.Fields(body)); n != text.Words {
			found = append(found, fmt.Sprintf("%s has %d words, not %d", text.File, n, text.Words))
		}
		if other, ok := first[sum]; ok {
			found = append(found, fmt.Sprintf("%s says the same as %s", text.File, other))
		} else {
			first[sum] = text.File
		}
	}
	for _, part := range parts {
		found = append(found, compare(part, texts, bodies)...)
	}
	return append(append(found, own("sealed", texts)...), own("final", texts)...)
}

// line looks at what one line of the list says about its text.
func line(text list.Text) []string {
	var found []string
	if !slices.Contains(parts, text.Part) {
		found = append(found, fmt.Sprintf("%s is in no part: %s", text.File, text.Part))
	}
	if !slices.Contains(sides, text.Side) {
		found = append(found, fmt.Sprintf("%s is on no side: %s", text.File, text.Side))
	}
	if text.Side == "people" && text.Year > 2021 {
		found = append(found, fmt.Sprintf("%s is by people and from %d", text.File, text.Year))
	}
	return found
}

// twoParts finds each source and topic that stands in more than one part.
func twoParts(texts []list.Text) []string {
	var found []string
	home := map[string]string{}
	for _, text := range texts {
		for _, name := range []string{"source " + text.Source, "topic " + text.Topic} {
			if part, ok := home[name]; ok && part != text.Part {
				found = append(found, fmt.Sprintf("%s stands in %s and %s", name, part, text.Part))
			} else {
				home[name] = text.Part
			}
		}
	}
	slices.Sort(found)
	return slices.Compact(found)
}

// alone finds each text by LLMs whose topic no text by people has in the same part.
func alone(texts []list.Text) []string {
	known := map[[2]string]bool{}
	for _, text := range texts {
		if text.Side == "people" {
			known[[2]string{text.Part, text.Topic}] = true
		}
	}
	var found []string
	for _, text := range texts {
		if text.Side == "llm" && !known[[2]string{text.Part, text.Topic}] {
			found = append(found, fmt.Sprintf("%s has no text by people on its topic, %s", text.File, text.Topic))
		}
	}
	return found
}

// compare holds the two sides of one part against each other: their kinds, then every mark.
func compare(part string, texts []list.Text, bodies []string) []string {
	said, kinds := map[string][]string{}, map[string]map[string]int{"people": {}, "llm": {}}
	all := map[string]bool{}
	for i, text := range texts {
		if text.Part != part || !slices.Contains(sides, text.Side) {
			continue
		}
		said[text.Side] = append(said[text.Side], bodies[i])
		kinds[text.Side][text.Kind]++
		all[text.Kind] = true
	}
	people, llm := said["people"], said["llm"]
	if len(people) == 0 && len(llm) == 0 {
		return []string{part + " has no text"}
	}
	for _, side := range sides {
		if len(said[side]) == 0 {
			return []string{fmt.Sprintf("%s has no text by %s", part, side)}
		}
	}
	var found []string
	for kind := range all {
		p, a := float64(kinds["people"][kind])/float64(len(people)), float64(kinds["llm"][kind])/float64(len(llm))
		if p == 0 {
			found = append(found, fmt.Sprintf("%s: llm alone has %s", part, kind))
		} else if a == 0 {
			found = append(found, fmt.Sprintf("%s: people alone have %s", part, kind))
		} else if p-a > 0.10 || a-p > 0.10 {
			found = append(found, fmt.Sprintf("%s: %s is %.0f%% of people and %.0f%% of llm", part, kind, 100*p, 100*a))
		}
	}
	slices.Sort(found)
	for _, m := range marks {
		if by := apart(counts(people, m), counts(llm, m)); by > allowed(len(people), len(llm)) {
			found = append(found, fmt.Sprintf("%s: %s the sides apart, by %.0f points", part, m.name, 100*by))
		}
	}
	for _, g := range groups(part, texts, bodies) {
		for _, m := range marks {
			if by := apart(counts(g.people, m), counts(g.llm, m)); by > allowed(len(g.people), len(g.llm)) {
				found = append(found, fmt.Sprintf("%s, %s: %s the sides apart, by %.0f points", part, g.kind, m.name, 100*by))
			}
		}
	}
	return found
}

// group is the texts of one kind in one part, by side.
type group struct {
	kind        string
	people, llm []string
}

// groups sorts one part by kind, and leaves out a kind that one side lacks.
func groups(part string, texts []list.Text, bodies []string) []group {
	by := map[string]*group{}
	for i, text := range texts {
		if text.Part != part {
			continue
		}
		if by[text.Kind] == nil {
			by[text.Kind] = &group{kind: text.Kind}
		}
		if text.Side == "llm" {
			by[text.Kind].llm = append(by[text.Kind].llm, bodies[i])
		} else {
			by[text.Kind].people = append(by[text.Kind].people, bodies[i])
		}
	}
	var sorted []group
	for _, kind := range slices.Sorted(maps.Keys(by)) {
		if g := by[kind]; len(g.people) > 0 && len(g.llm) > 0 {
			sorted = append(sorted, *g)
		}
	}
	return sorted
}

func counts(bodies []string, m mark) []int {
	n := make([]int, len(bodies))
	for i, body := range bodies {
		n[i] = m.count(body)
	}
	return n
}

// own asks a part for a model and a kind that no other part has.
func own(part string, texts []list.Text) []string {
	models, kinds := map[string]bool{}, map[string]bool{}
	for _, text := range texts {
		if text.Part != part {
			models[text.Model], kinds[text.Kind] = true, true
		}
	}
	var found []string
	if !slices.ContainsFunc(texts, func(t list.Text) bool { return !models[t.Model] }) {
		found = append(found, part+" has no model of its own")
	}
	if !slices.ContainsFunc(texts, func(t list.Text) bool { return !kinds[t.Kind] }) {
		found = append(found, part+" has no kind of its own")
	}
	return found
}

// few asks each part for a least count of texts on each side.
func few(texts []list.Text, least map[string]int) []string {
	count := map[string]int{}
	for _, text := range texts {
		count[text.Part+text.Side]++
	}
	var found []string
	for _, part := range parts {
		for _, side := range sides {
			if n := count[part+side]; n < least[side] {
				found = append(found, fmt.Sprintf("%s has %d texts by %s, not %d", part, n, side, least[side]))
			}
		}
	}
	return found
}

// table has a line for each mark of each kind in each part: how far it tells the sides apart, and how far it may.
func table(texts []list.Text, bodies []string) []string {
	var lines []string
	for _, part := range parts {
		for _, g := range groups(part, texts, bodies) {
			for _, m := range marks {
				name := m.name[:strings.LastIndex(m.name, " ")]
				lines = append(lines, fmt.Sprintf("%-14s  %-38s  %3.0f of %3.0f points", part+", "+g.kind, name, 100*apart(counts(g.people, m), counts(g.llm, m)), 100*allowed(len(g.people), len(g.llm))))
			}
		}
	}
	return lines
}
