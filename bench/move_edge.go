package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/whaaaley/cant/bench/yard"
)

// move holds a tool as it lies in its folder against its last commit, beside every version of the other tool.
func move(path, module string) error {
	side, other, err := whose(module)
	if err != nil {
		return err
	}
	if err := settled(); err != nil {
		return err
	}
	limit, tune, err := load(path, "tune")
	if err != nil {
		return err
	}
	rounds := filepath.Join(filepath.Dir(path), "rounds.tsv")
	commits, err := versions(rounds, other)
	if err != nil {
		return err
	}
	head, err := git(side, "rev-parse", "--short", "HEAD")
	if err != nil {
		return err
	}
	measured, all, err := against(side, other, head, commits, limit, tune)
	if err != nil {
		return err
	}
	said, columns := tell(name(side), module, merge(all, commits), time.Now().Format("2006-01-02 15:04"), head, commits[0], measured, len(commits))
	fmt.Print(said)
	return note(rounds, columns...)
}

// settled refuses to measure while the yardstick or a program it starts is changed, since a round names only commits and the code in src/.
func settled() error {
	for _, project := range []string{cant, recant} {
		open, err := git(project, "status", "--porcelain", "--", "bench", "go.mod")
		if err != nil {
			return err
		}
		if open != "" {
			return fmt.Errorf("commit or take back what is open in bench/ of %s first", name(project))
		}
	}
	return nil
}

// whose finds the tool that has the module, and gives the other one too.
func whose(module string) (side, other string, err error) {
	for _, pair := range [][2]string{{cant, recant}, {recant, cant}} {
		if _, err := os.Stat(filepath.Join(pair[0], "src/modules", module)); err == nil {
			return pair[0], pair[1], nil
		}
	}
	return "", "", fmt.Errorf("neither cant nor recant has a module %s", module)
}

// against gives the checksum of the code it measured, and one verdict for each version of the other tool.
func against(side, other, head string, commits []string, limit, tune []yard.Text) (string, []yard.Verdict, error) {
	temp, err := os.MkdirTemp("", "cant-bench-")
	if err != nil {
		return "", nil, err
	}
	defer os.RemoveAll(temp)
	measured, err := tree(side, temp)
	if err != nil {
		return "", nil, err
	}
	before, err := at(side, head, temp)
	if err != nil {
		return "", nil, err
	}
	all := make([]yard.Verdict, len(commits))
	for i, commit := range commits {
		folder, err := at(other, commit, temp)
		if err != nil {
			return "", nil, err
		}
		if all[i], err = meet(side, before, folder, limit, tune); err != nil {
			return "", nil, err
		}
	}
	return measured, all, nil
}

// meet holds a tool's two versions against one version of the other.
func meet(side, before, other string, limit, tune []yard.Text) (yard.Verdict, error) {
	if side == cant {
		return detectors(before, other, limit, tune)
	}
	old, err := writer(before, tune)
	if err != nil {
		return yard.Verdict{}, err
	}
	new, err := writer(side, tune)
	if err != nil {
		return yard.Verdict{}, err
	}
	d, err := reader(other, limit, after(tune, old), after(tune, new))
	return yard.Rewriters(limit, tune, d, old, new), err
}

func detectors(before, other string, limit, tune []yard.Text) (yard.Verdict, error) {
	r, err := writer(other, tune)
	if err != nil {
		return yard.Verdict{}, err
	}
	old, err := reader(before, limit, tune, after(tune, r))
	if err != nil {
		return yard.Verdict{}, err
	}
	new, err := reader(cant, limit, tune, after(tune, r))
	return yard.Detectors(limit, tune, r, old, new), err
}

// versions gives the newest commit of a tool, then each older one that a round has met and whose code differs.
func versions(rounds, project string) ([]string, error) {
	newest, err := git(project, "rev-parse", "--short", "HEAD")
	if err != nil {
		return nil, err
	}
	file, err := os.ReadFile(rounds)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	seen := map[string]bool{}
	var found []string
	for _, commit := range append([]string{newest}, met(string(file), name(project))...) {
		tree, err := git(project, "rev-parse", commit+":src")
		if err != nil {
			return nil, err
		}
		if !seen[tree] {
			seen[tree] = true
			found = append(found, commit)
		}
	}
	return found, nil
}
