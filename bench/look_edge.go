package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/whaaaley/bloodhound/bench/yard"
)

// look shows a part that nobody reads, and writes the call down. The final one is shown once.
func look(path, part string, measure func(path, part string) (string, error)) error {
	calls := filepath.Join(filepath.Dir(path), "calls.tsv")
	file, err := os.ReadFile(calls)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if part == "final" && strings.Contains("\n"+string(file), "\nfinal\t") {
		return errors.New("the final part was opened before, and it counts only once")
	}
	if dirty, err := git("status", "--porcelain"); err != nil || dirty != "" {
		return errors.New("commit or take back what is open first")
	}
	commit, err := git("rev-parse", "--short", "HEAD")
	if err != nil {
		return err
	}
	return record(path, part, measure, []string{part, time.Now().Format("2006-01-02 15:04"), commit})
}

// record shows a part and writes the call down, which counts only once the numbers are there.
func record(path, part string, measure func(path, part string) (string, error), columns []string) error {
	said, err := measure(path, part)
	if err != nil {
		return err
	}
	if err := note(filepath.Join(filepath.Dir(path), "calls.tsv"), columns...); err != nil {
		return err
	}
	fmt.Print(said)
	return nil
}

// totals gives the numbers of a part.
func totals(path, part string) (string, error) {
	limit, texts, err := load(path, part)
	if err != nil {
		return "", err
	}
	d, err := reader(".", limit, texts)
	if err != nil {
		return "", err
	}
	rows := append(yard.Measure(limit, texts, d), yard.Models(limit, texts, d)...)
	return table(part, rows) + fmt.Sprintf("  a text is flagged above %.3f\n", yard.Limit(limit, d)), nil
}

func show(path, part string) error {
	said, err := totals(path, part)
	fmt.Print(said)
	return err
}
