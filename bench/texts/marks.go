package main

import (
	"math"
	"regexp"
	"slices"
	"strings"
)

// mark is something one can count in a text without reading it.
type mark struct {
	name  string // with its verb, as the check's line says it
	count func(string) int
}

func hits(pattern string) func(string) int {
	re := regexp.MustCompile(pattern)
	return func(body string) int { return len(re.FindAllStringIndex(body, -1)) }
}

var marks = []mark{
	{"words tell", func(body string) int { return len(strings.Fields(body)) }},
	{"paragraphs tell", hits(`\S\n\n+\S`)},
	{"British spellings tell", hits(`(?i)\b(?:\pL+(?:isation|ised|ising|ogue)|(?:colou|behaviou|favou|honou|labou|harbou|neighbou|humou|rumou)r\pL*|centres?|metres?|theatres?|defence|licence|grey|whilst|travell\pL+|cancell(?:ed|ing))\b`)},
	{"numbers tell", hits(`\d+(?:[.,]\d+)*`)},
	{"headings tell", hits(`(?m)^#{1,6} |^(?:=|-){3,}$`)},
	{"list lines tell", hits(`(?m)^\s*(?:[-*+•]|\d+[.)]) `)},
	{"bold tells", hits(`\*\*[^*\n]+\*\*|__[^_\n]+__`)},
	{"italics tell", hits(`(?:^|[\s(])\*[^*\s][^*\n]*\*(?:[\s,.!?:;)]|$)|(?:^|[\s(])_[^_\s][^_\n]*_(?:[\s,.!?:;)]|$)`)},
	{"quoted lines tell", hits(`(?m)^ *>`)},
	{"tables and formulas tell", hits(`(?m)^\s*\|.*\||\$[^$\n\d][^$\n]*\$`)},
	{"code tells", hits("`[^`\n]+`|(?m)^```")},
	{"links tell", hits(`\]\(|https?://`)},
	{"wrapped lines tell", hits(`[\pL,;]\n[\pL]`)},
	{"spaces before a comma or period tell", hits(`\pL [,.](?:\s|$)`)},
	{"doubled spaces tell", hits(`\S  +\S`)},
	{"curly quotes tell", hits(`[‘’“”]`)},
	{"double dashes tell", hits(`\pL ?-- ?\pL`)},
	{"an end without a period tells", func(body string) int {
		end := strings.TrimRight(body, " \n\t\"'”’)*_`")
		if end == "" || !strings.ContainsAny(end[len(end)-1:], ".!?") {
			return 1
		}
		return 0
	}},
}

// apart is the most by which the shares of two sides on one side of a limit differ, from 0 to 1, over every limit.
func apart(a, b []int) float64 {
	most := 0.0
	for _, limit := range slices.Concat(a, b) {
		most = max(most, math.Abs(share(a, limit)-share(b, limit)))
	}
	return most
}

func share(counts []int, limit int) float64 {
	under := 0
	for _, n := range counts {
		if n <= limit {
			under++
		}
	}
	return float64(under) / float64(len(counts))
}

// allowed is 10 points and what chance gives in 99 of 100 sets of these sizes, by Kolmogorov and Smirnov's test.
func allowed(a, b int) float64 {
	return 0.10 + 1.63*math.Sqrt(float64(a+b)/float64(a*b))
}
