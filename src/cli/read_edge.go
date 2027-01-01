package cli

import (
	"io"
	"os"
)

// read gives the text of a file, or of standard input for -.
func read(name string, stdin io.Reader) (string, error) {
	if name == "-" {
		text, err := io.ReadAll(stdin)
		return string(text), err
	}
	text, err := os.ReadFile(name)
	return string(text), err
}
