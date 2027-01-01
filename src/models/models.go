// Package models says which model wrote a text, and how sure that is.
package models

// Sure is how sure it is, in percent, that this model wrote the text, or people.
type Sure struct {
	Model   string
	Percent int
}

// Guess gives every model and people, the surest first, 100% together. A text without a word gets none.
func Guess(text string) []Sure { return nil }
