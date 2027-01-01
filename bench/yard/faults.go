package yard

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

var (
	code     = regexp.MustCompile("(?s)```.*?```|`[^`\n]+`")
	link     = regexp.MustCompile(`https?://[^\s)>"]+`)
	number   = regexp.MustCompile(`\d+(?:[.,:/-]\d+)*`)
	quote    = regexp.MustCompile(`"[^"\n]+"|“[^”\n]+”`)
	negation = regexp.MustCompile(`(?i)\b(?:not|cannot|never|no|none|nor|neither|nothing|nobody|nowhere|without|hardly)\b|n['’]t\b`)
	word     = regexp.MustCompile(`\pL[\pL'’]*`)
	sentence = regexp.MustCompile(`[.!?:]["')*_]*\s+|\n\s*\n|\n\s*(?:[-*#>]|\d+[.)])\s+`)
)

// Faults names each thing that a rewritten text lost, gained or changed.
func Faults(before, after string) []string {
	if before == after {
		return nil
	}
	var found []string
	say := func(what, which string) { found = append(found, what+": "+which) }
	for _, kind := range []struct {
		name string
		is   *regexp.Regexp
	}{{"a piece of code", code}, {"a link", link}, {"a quote", quote}, {"a number", number}} {
		if which, ok := moved(kind.is.FindAllString(before, -1), kind.is.FindAllString(after, -1)); ok {
			say(kind.name+" is gone, new or changed", which)
		}
		if kind.is == code || kind.is == link {
			before, after = kind.is.ReplaceAllString(before, " "), kind.is.ReplaceAllString(after, " ")
		}
	}
	if a, b := len(negation.FindAllString(before, -1)), len(negation.FindAllString(after, -1)); a != b {
		say(`a word such as "not" is gone or new`, fmt.Sprintf("%d before, %d after", a, b))
	}
	if which, ok := names(before, after); ok {
		say("a name is gone or new", which)
	}
	if a, b := len(strings.Fields(before)), len(strings.Fields(after)); 10*max(a-b, b-a) > a {
		say("the length changed by more than 10%", fmt.Sprintf("%d words before, %d after", a, b))
	}
	if r, ok := foreign(before, after); ok {
		say("a letter or sign came in", fmt.Sprintf("%U", r))
	}
	if which, ok := lonely(before, after); ok {
		say("a sentence has no counterpart", which)
	} else if which, ok := lonely(after, before); ok {
		say("a sentence has no counterpart", which)
	}
	return found
}

// moved finds the first thing that one list has more often than the other.
func moved(a, b []string) (string, bool) {
	left := map[string]int{}
	for _, s := range a {
		left[s]++
	}
	for _, s := range b {
		left[s]--
	}
	for _, s := range slices.Sorted(maps.Keys(left)) {
		if left[s] != 0 {
			return s, true
		}
	}
	return "", false
}

// names looks for words with a capital inside a sentence: each has to stay as often as it stood, and no new one may come.
func names(before, after string) (string, bool) {
	a, b := tally(before), tally(after)
	for _, name := range inside(before) {
		if b[name] == 0 || a[strings.ToLower(name)] == 0 && b[name] < a[name] {
			return name, true
		}
	}
	for _, name := range inside(after) {
		if a[name] == 0 && a[strings.ToLower(name)] == 0 {
			return name, true
		}
	}
	return "", false
}

func tally(text string) map[string]int {
	n := map[string]int{}
	for _, w := range word.FindAllString(text, -1) {
		n[w]++
	}
	return n
}

// inside gives the words with a capital that don't begin a sentence.
func inside(text string) []string {
	var found []string
	for _, s := range sentence.Split(text, -1) {
		for i, w := range word.FindAllString(s, -1) {
			if i > 0 && unicode.IsUpper([]rune(w)[0]) && w != "I" && !strings.HasPrefix(w, "I'") {
				found = append(found, w)
			}
		}
	}
	return found
}

// foreign finds a letter or sign outside a keyboard's that stands more often than before.
func foreign(before, after string) (rune, bool) {
	n := map[rune]int{}
	for _, r := range before {
		n[r]++
	}
	for _, r := range after {
		if r >= ' ' && r <= '~' || r == '\n' || r == '\t' {
			continue
		}
		if n[r]--; n[r] < 0 {
			return r, true
		}
	}
	return 0, false
}

// small words say too little to recognize a sentence by.
var small = map[string]bool{}

func init() {
	for w := range strings.FieldsSeq("the and for are was were has have had that this these those with from into but not you your his her she him they them their its our who what when where which than then there will would can could should may might been being also just more most very one all any some such") {
		small[w] = true
	}
}

func content(s string) []string {
	var found []string
	for _, w := range word.FindAllString(strings.ToLower(s), -1) {
		if r := []rune(w); len(r) > 2 && !small[w] {
			found = append(found, string(r[:min(len(r), 5)]))
		}
	}
	return found
}

// lonely finds a sentence of a whose words stand in no two neighboring sentences of b, by half of them at least.
func lonely(a, b string) (string, bool) {
	var there []map[string]bool
	for _, s := range sentence.Split(b, -1) {
		set := map[string]bool{}
		for _, w := range content(s) {
			set[w] = true
		}
		there = append(there, set)
	}
	for _, s := range sentence.Split(a, -1) {
		words := content(s)
		if len(words) == 0 {
			continue
		}
		best := 0
		for i := range there {
			n := 0
			for _, w := range words {
				if there[i][w] || i+1 < len(there) && there[i+1][w] {
					n++
				}
			}
			best = max(best, n)
		}
		if 2*best < len(words) {
			return strings.TrimSpace(s), true
		}
	}
	return "", false
}
