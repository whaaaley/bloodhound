package cli

import (
	"io"
	"os"
)

// open gives the text of a file, or of standard input for -.
func open(name string, stdin io.Reader) (string, error) {
	if name == "-" {
		text, err := io.ReadAll(stdin)
		return string(text), err
	}
	text, err := os.ReadFile(name)
	return string(text), err
}
