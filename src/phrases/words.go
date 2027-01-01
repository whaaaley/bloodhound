package phrases

import (
	"strings"
	"unicode"
)

// Word is a word of a text in small letters, and where it stands.
type Word struct {
	Text         string
	Line, Column int
	Follows      bool // nothing but a gap stands between it and the word before
}

// Words gives the words outside of code. A sign or an empty line parts two words, the end of a line doesn't.
func Words(text string) []Word {
	var all []Word
	follows, fenced := false, false
	number := 0
	for line := range strings.Lines(text) {
		number++
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			fenced, follows = !fenced, false
			continue
		}
		if fenced || trimmed == "" {
			follows = false
			continue
		}
		all, follows = words(all, line, number, follows)
	}
	return all
}

func words(all []Word, line string, number int, follows bool) ([]Word, bool) {
	letters := []rune(strings.ReplaceAll(line, "’", "'"))
	for i := 0; i < len(letters); {
		switch {
		case letters[i] == '`':
			follows = false
			if end := strings.IndexRune(string(letters[i+1:]), '`'); end >= 0 {
				i += len([]rune(string(letters[i+1:])[:end])) + 1
			}
			i++
		case unicode.IsSpace(letters[i]):
			i++
		case letter(letters[i]):
			end := i + 1
			for end < len(letters) && (letter(letters[end]) || letters[end] == '\'' && end+1 < len(letters) && letter(letters[end+1])) {
				end++
			}
			all = append(all, Word{strings.ToLower(string(letters[i:end])), number, i + 1, follows})
			follows, i = true, end
		default:
			follows = false
			i++
		}
	}
	return all, follows
}

func letter(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' }
