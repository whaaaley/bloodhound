package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/whaaaley/cant/bench/yard"
)

// look shows a part that nobody reads, and writes the call down. The final one is shown once.
func look(path, part string) error {
	calls := filepath.Join(filepath.Dir(path), "calls.tsv")
	file, err := os.ReadFile(calls)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if part == "final" && strings.Contains("\n"+string(file), "\nfinal\t") {
		return errors.New("the final part was opened before, and it counts only once")
	}
	columns := []string{part, time.Now().Format("2006-01-02 15:04")}
	for _, project := range []string{cant, recant} {
		if dirty, err := git(project, "status", "--porcelain"); err != nil || dirty != "" {
			return fmt.Errorf("commit or take back what is open in %s first", project)
		}
		commit, err := git(project, "rev-parse", "--short", "HEAD")
		if err != nil {
			return err
		}
		columns = append(columns, commit)
	}
	if err := note(calls, columns...); err != nil {
		return err
	}
	return show(path, part)
}

// show prints the totals of a part, before recant and after it.
func show(path, part string) error {
	limit, texts, err := load(path, part)
	if err != nil {
		return err
	}
	r, err := writer(recant, texts)
	if err != nil {
		return err
	}
	rewritten := after(texts, r)
	d, err := reader(cant, limit, texts, rewritten)
	if err != nil {
		return err
	}
	for _, set := range []struct {
		name  string
		texts []yard.Text
	}{{"as written", texts}, {"after recant", rewritten}} {
		fmt.Printf("%-20s  %6s  %5s  %-22s  %s\n", set.name, "people", "ai", "hits in 100 ai", "false alarms in 100 people")
		for _, row := range append(yard.Measure(limit, set.texts, d), yard.Models(limit, set.texts, d)...) {
			fmt.Printf("  %-18s  %6d  %5d  %5.1f (%.1f to %.1f)  %5.1f (%.1f to %.1f)\n", row.Name, row.People, row.AI, row.Hits.Value, row.Hits.Low, row.Hits.High, row.False.Value, row.False.Low, row.False.High)
		}
	}
	return nil
}

// pairs prints 30 texts by AI of tune beside what recant made of them, for a reader who judges whether both say the same.
func pairs(path string) error {
	_, tune, err := load(path, "tune")
	if err != nil {
		return err
	}
	r, err := writer(recant, tune)
	if err != nil {
		return err
	}
	changed := slices.DeleteFunc(tune, func(t yard.Text) bool { return !t.AI || r(t.Body) == t.Body })
	// The same texts come each time as long as recant changes them, drawn by the checksum of each.
	slices.SortFunc(changed, func(a, b yard.Text) int { return strings.Compare(digest(a.Body), digest(b.Body)) })
	for i, t := range changed[:min(30, len(changed))] {
		fmt.Printf("# Pair %d\n\n## First\n\n%s\n## Second\n\n%s\n", i+1, t.Body, r(t.Body))
	}
	return nil
}

func digest(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
