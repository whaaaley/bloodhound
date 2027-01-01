package main

import (
	"crypto/sha256"
	"fmt"
	"slices"
	"strings"

	"github.com/whaaaley/bloodhound/bench/list"
	"github.com/whaaaley/bloodhound/bench/yard"
)

// choose gives the texts that set the limit, and those of one part. The suite has LLM texts alone, so the people of tune stand beside it.
func choose(all []list.Text, part string) (limit, texts []list.Text) {
	for _, t := range all {
		if t.Part == "build" && !list.Learns(t.Source) {
			limit = append(limit, t)
		} else if t.Part == part || t.Part == "tune" && (part == "both" || part == "suite" && t.Side == "people") {
			texts = append(texts, t)
		}
	}
	return limit, texts
}

// measures gives the texts of the suite on topics that nothing learned from.
func measures(suite []list.Written) []yard.Text {
	var texts []yard.Text
	for _, t := range suite {
		if list.Measures(t.Topic) {
			texts = append(texts, yard.Text{Source: t.Topic, Model: t.Model, Kind: list.Kind(t.Topic), LLM: true, Body: t.Body})
		}
	}
	return texts
}

// bodies gives each text once, in the order of their checksums, so that a program learns nothing from where a text stands.
func bodies(sets ...[]yard.Text) []string {
	var all []string
	for _, set := range sets {
		for _, t := range set {
			all = append(all, t.Body)
		}
	}
	slices.SortFunc(all, func(a, b string) int { return strings.Compare(digest(a), digest(b)) })
	return slices.Compact(all)
}

func digest(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
