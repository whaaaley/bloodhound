package main

import (
	"fmt"

	"github.com/whaaaley/bloodhound/bench/yard"
)

// table prints rows under a name, one line each.
func table(name string, rows []yard.Row) string {
	said := fmt.Sprintf("%-20s  %6s  %5s  %-22s  %-20s  %s\n", name, "people", "llm", "hits in 100 llm", "false alarms in 100", "hits at 1 false alarm in 100 here")
	for _, row := range rows {
		said += fmt.Sprintf("  %-18s  %6d  %5d  %-22s  %-20s  %s\n", row.Name, row.People, row.LLM, row.Hits, row.False, row.Even)
	}
	return said
}
