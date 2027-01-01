package main

import (
	"fmt"
	"strings"

	"github.com/whaaaley/cant/bench/yard"
)

// name is what a project is called in the rounds.
func name(project string) string {
	if project == cant {
		return "cant"
	}
	return "recant"
}

// merge gives the verdict against the newest version of the other tool, which comes first. Against an older one it's enough not to fall.
func merge(all []yard.Verdict, commits []string) yard.Verdict {
	v := all[0]
	for i, older := range all[1:] {
		for _, reason := range older.Reasons {
			if strings.HasPrefix(reason, "finds less") || strings.HasPrefix(reason, "hides less") {
				v.Kept, v.Reasons = false, append(v.Reasons, reason+", against "+commits[i+1])
			}
		}
	}
	return v
}

// met gives the commits of a tool that the rounds name. A round names its own tool's commit first, then the other's.
func met(rounds, tool string) []string {
	var commits []string
	for line := range strings.Lines(rounds) {
		v := strings.Split(line, "\t")
		if len(v) < 9 {
			continue
		}
		if v[1] == tool {
			commits = append(commits, v[7])
		} else {
			commits = append(commits, v[8])
		}
	}
	return commits
}

// tell gives what a move says on the screen, and its line in the rounds.
func tell(tool, module string, v yard.Verdict, when, head, other, measured string, versions int) (said string, columns []string) {
	word := "out"
	if v.Kept {
		word = "kept"
	}
	said = fmt.Sprintf("%s %s: %s, %+.1f points (%+.1f to %+.1f), against %d versions\n", tool, module, word, v.Gain.Value, v.Gain.Low, v.Gain.High, versions)
	for _, reason := range v.Reasons {
		said += "  " + reason + "\n"
	}
	columns = []string{when, tool, module, word}
	for _, n := range []float64{v.Gain.Value, v.Gain.Low, v.Gain.High} {
		columns = append(columns, fmt.Sprintf("%.1f", n))
	}
	return said, append(columns, head, other, measured, strings.Join(v.Reasons, "; "))
}
