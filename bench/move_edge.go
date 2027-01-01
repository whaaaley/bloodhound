package main

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/whaaaley/bloodhound/bench/yard"
)

// move holds bloodhound as it lies in its folder against its last commit.
func move(path, module string) error {
	if _, err := os.Stat(filepath.Join("src/modules", module)); err != nil {
		return fmt.Errorf("bloodhound has no module %s", module)
	}
	if err := settled(); err != nil {
		return err
	}
	head, err := git("rev-parse", "--short", "HEAD")
	if err != nil {
		return err
	}
	measured, v, err := against(path, head)
	if err != nil {
		return err
	}
	said, columns := tell(module, v, time.Now().Format("2006-01-02 15:04"), head, measured)
	fmt.Print(said)
	return note(filepath.Join(filepath.Dir(path), "rounds.tsv"), columns...)
}

// settled refuses to measure while the yardstick or a program it starts is changed, since a round names only a commit and the code in src/.
func settled() error {
	open, err := git("status", "--porcelain", "--", "bench", "go.mod")
	if err == nil && open != "" {
		err = errors.New("commit or take back what is open in bench/ first")
	}
	return err
}

// against gives the checksum of the code it measured, and the verdict on it beside a commit.
func against(path, head string) (string, yard.Verdict, error) {
	temp, err := os.MkdirTemp("", "bloodhound-bench-")
	if err != nil {
		return "", yard.Verdict{}, err
	}
	defer os.RemoveAll(temp)
	measured, err := tree(temp)
	if err != nil {
		return "", yard.Verdict{}, err
	}
	before, err := at(head, temp)
	if err != nil {
		return "", yard.Verdict{}, err
	}
	v, err := meet(path, before)
	return measured, v, err
}

// meet measures the version in a folder and the one here on the same texts: those of tune and of the suite together, then each set by itself.
func meet(path, before string) (yard.Verdict, error) {
	limit, tune, err := load(path, "tune")
	if err != nil {
		return yard.Verdict{}, err
	}
	_, suite, err := load(path, "suite")
	if err != nil {
		return yard.Verdict{}, err
	}
	all := slices.Clone(tune)
	for _, t := range suite {
		if t.AI {
			all = append(all, t)
		}
	}
	old, err := reader(before, limit, all)
	if err != nil {
		return yard.Verdict{}, err
	}
	new, err := reader(".", limit, all)
	if err != nil {
		return yard.Verdict{}, err
	}
	parts := map[string]yard.Verdict{"tune": yard.Detectors(limit, tune, old, new), "the suite": yard.Detectors(limit, suite, old, new)}
	for _, name := range slices.Sorted(maps.Keys(parts)) {
		fmt.Printf("%s: %+.1f points (%+.1f to %+.1f)\n", name, parts[name].Gain.Value, parts[name].Gain.Low, parts[name].Gain.High)
	}
	return judge(yard.Detectors(limit, all, old, new), parts), nil
}
