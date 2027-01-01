package yard

import (
	"fmt"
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
	token    = regexp.MustCompile(number.String() + "|" + word.String())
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
			say(kind.name+" is gone, new, changed or moved", which)
		}
		if kind.is == code || kind.is == link {
			before, after = kind.is.ReplaceAllString(before, " "), kind.is.ReplaceAllString(after, " ")
		}
	}
	if which, ok := moved(denied(before), denied(after)); ok {
		say(`a word such as "not" is gone, new or in another place`, which)
	}
	if which, ok := names(before, after); ok {
		say("a name is gone, new or moved", which)
	}
	if which, ok := parted(before, after); ok {
		say("a number or name now stands beside another word", which)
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

// moved finds the first place where two lists differ, in what they hold or in its order.
func moved(a, b []string) (string, bool) {
	for i := range max(len(a), len(b)) {
		if i >= len(a) {
			return b[i], true
		}
		if i >= len(b) || a[i] != b[i] {
			return a[i], true
		}
	}
	return "", false
}

// denied gives what each word such as "not" belongs to: the next word with a meaning in its sentence, or else the one before.
func denied(text string) []string {
	var found []string
	for _, s := range sentence.Split(text, -1) {
		for _, at := range negation.FindAllStringIndex(s, -1) {
			if next := content(s[at[1]:]); len(next) > 0 {
				found = append(found, "not "+next[0])
			} else if last := content(s[:at[0]]); len(last) > 0 {
				found = append(found, last[len(last)-1]+" not")
			} else {
				found = append(found, "not")
			}
		}
	}
	return found
}

// parted finds a number or name whose neighbor still stands in the text, but no longer beside it. Then it's said of something else.
func parted(before, after string) (string, bool) {
	a, b := beside(before), beside(after)
	if len(a) != len(b) {
		return "", false // names and numbers that came or went are told by others
	}
	left := map[string]int{}
	for _, w := range content(after) {
		left[w]++
	}
	for _, w := range content(before) {
		left[w]--
	}
	for i := range a {
		for side := range 2 {
			if w := a[i].next[side]; w != "" && w != b[i].next[side] && left[w] >= 0 {
				return a[i].what + " and " + w, true
			}
		}
	}
	return "", false
}

// held is a number or name, with the nearest word with a meaning before and after it in its sentence.
type held struct {
	what string
	next [2]string
}

func beside(text string) []held {
	known := map[string]bool{}
	for _, name := range inside(text) {
		known[name] = true
	}
	var found []held
	for _, s := range sentence.Split(text, -1) {
		for _, at := range token.FindAllStringIndex(s, -1) {
			what := s[at[0]:at[1]]
			if !known[what] && !number.MatchString(what) {
				continue
			}
			h := held{what: what}
			if last := content(s[:at[0]]); len(last) > 0 {
				h.next[0] = last[len(last)-1]
			}
			if next := content(s[at[1]:]); len(next) > 0 {
				h.next[1] = next[0]
			}
			found = append(found, h)
		}
	}
	return found
}

// names looks for words with a capital inside a sentence: each has to stay as often as it stood and in the same order, and no new one may come.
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
	// A word that also stands in small letters is no sure name, so its place says nothing.
	known := map[string]bool{}
	for _, name := range inside(before) {
		known[name] = a[strings.ToLower(name)] == 0
	}
	order := func(text string) []string {
		return slices.DeleteFunc(word.FindAllString(text, -1), func(w string) bool { return !known[w] })
	}
	return moved(order(before), order(after))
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
