package kinds

import "strings"

type counts struct {
	words, headings, items, blocks, paragraphs, ends, numbers int
	me, you, they, said, past                                 int
}

func count(plain string) counts {
	c := counts{words: 1}
	for line := range strings.Lines(plain) {
		c.line(strings.TrimSpace(line))
	}
	c.paragraphs = strings.Count(plain, "\n\n") + 1
	for word := range strings.FieldsSeq(plain) {
		c.words++
		c.word(word)
	}
	return c
}

func (c *counts) line(line string) {
	switch {
	case strings.HasPrefix(line, "#"):
		c.headings++
	case strings.HasPrefix(line, "- "):
		c.items++
	case strings.HasPrefix(line, "```"):
		c.blocks++
	}
}

func (c *counts) word(word string) {
	if strings.ContainsAny(word[len(word)-1:], ".!?") {
		c.ends++
	}
	if word[0] >= '0' && word[0] <= '9' {
		c.numbers++
	}
	word = strings.Trim(word, `.,;:!?"'()`)
	if strings.HasSuffix(word, "ed") {
		c.past++
	}
	// Only a short word can be one of these, so a long one isn't made small.
	if len(word) > 7 {
		return
	}
	switch strings.ToLower(word) {
	case "i", "my", "me", "i'm", "i've", "i'd", "mine":
		c.me++
	case "you", "your", "you're", "you'd", "you'll":
		c.you++
	case "he", "she", "his", "her", "him":
		c.they++
	case "said", "says", "told":
		c.said++
	}
}
