package read

import (
	"unicode"
	"unicode/utf8"
)

// A piece is known by a number made of its letters, so that no text is cut into strings. Words and runs begin differently, and the two never meet.
const (
	wordSeed = 0x9e3779b97f4a7c15
	runSeed  = 0xc2b2ae3d27d4eb4f
	times    = 0xff51afd7ed558ccd
)

func step(key uint64, r rune) uint64 { return (key ^ uint64(r)) * times }

// done spreads the number over all its bits. 0 marks a free place in the index.
func done(key uint64) uint64 {
	key ^= key >> 32
	key *= times
	key ^= key >> 29
	return max(key, 1)
}

// pair takes the first word's key already spread, or words that differ in one sign would meet.
func pair(spread, key uint64) uint64 { return (spread ^ key) * times }

const (
	sign = iota
	space
	letter
	quote
)

// small holds what each ASCII sign is, and its small letter.
var small = func() (all [utf8.RuneSelf]struct{ kind, lower uint8 }) {
	for r := range rune(utf8.RuneSelf) {
		all[r].kind, all[r].lower = kindOf(r), uint8(unicode.ToLower(r))
	}
	return all
}()

func kindOf(r rune) uint8 {
	switch {
	case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_':
		return letter
	case r == '\'':
		return quote
	case unicode.IsSpace(r):
		return space
	}
	return sign
}

// Words adds the key of each word and sign in small letters, and of each two that stand together.
func Words(keys []uint64, text string) []uint64 {
	last, now, open := uint64(0), uint64(wordSeed), false
	end := func(key uint64) {
		spread := done(key)
		keys = append(keys, spread)
		if last != 0 {
			keys = append(keys, done(pair(last, key)))
		}
		last = spread
	}
	for _, r := range text {
		var kind uint8
		if r < utf8.RuneSelf {
			kind, r = small[r].kind, rune(small[r].lower)
		} else {
			r = unicode.ToLower(r)
			kind = kindOf(r)
		}
		if kind == letter || kind == quote && open {
			now, open = step(now, r), true
			continue
		}
		if open {
			end(now)
			now, open = wordSeed, false
		}
		if kind != space {
			end(step(wordSeed, r))
		}
	}
	if open {
		end(now)
	}
	return keys
}

// Run is the key of one run.
func Run(piece string) uint64 {
	key := uint64(runSeed)
	for _, r := range piece {
		key = step(key, r)
	}
	return done(key)
}

// Runs adds the key of each run of two to four letters, with every gap as one space.
func Runs(keys []uint64, text string) []uint64 {
	// one, two and three are the runs that the next letter makes longer.
	var one, two, three uint64
	gap := false
	add := func(r rune) {
		next := step(runSeed, r)
		if one != 0 {
			one = step(one, r)
			keys = append(keys, done(one))
		}
		if two != 0 {
			two = step(two, r)
			keys = append(keys, done(two))
		}
		if three != 0 {
			keys = append(keys, done(step(three, r)))
		}
		one, two, three = next, one, two
	}
	for _, r := range text {
		if r < utf8.RuneSelf && small[r].kind == space || r >= utf8.RuneSelf && unicode.IsSpace(r) {
			gap = true
			continue
		}
		if gap && one != 0 {
			add(' ')
		}
		gap = false
		add(r)
	}
	return keys
}
