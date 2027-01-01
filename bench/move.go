package main

import (
	"fmt"
	"strings"

	"github.com/whaaaley/bloodhound/bench/yard"
)

// tell gives what a move says on the screen, and its line in the rounds.
func tell(module string, v yard.Verdict, when, head, measured string) (said string, columns []string) {
	word := "out"
	if v.Kept {
		word = "kept"
	}
	said = fmt.Sprintf("%s: %s, %+.1f points (%+.1f to %+.1f)\n", module, word, v.Gain.Value, v.Gain.Low, v.Gain.High)
	for _, reason := range v.Reasons {
		said += "  " + reason + "\n"
	}
	columns = []string{when, module, word}
	for _, n := range []float64{v.Gain.Value, v.Gain.Low, v.Gain.High} {
		columns = append(columns, fmt.Sprintf("%.1f", n))
	}
	return said, append(columns, head, measured, strings.Join(v.Reasons, "; "))
}
