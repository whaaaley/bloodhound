package list

import (
	"os"
	"path/filepath"
)

// Path is where the maintainer's list stands, or one in this folder for somebody without a home.
func Path() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "texts.tsv"
	}
	return filepath.Join(home, ".local/share/cant/texts.tsv")
}

// Load reads the list at a path.
func Load(path string) ([]Text, error) {
	file, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Parse(string(file))
}

// Read gives one text of the list at a path. The sealed and the final part stand in folders of their own beside the list's.
func Read(path string, text Text) (string, error) {
	folder := filepath.Dir(path)
	from := filepath.Join(folder, "texts")
	if text.Part == "sealed" || text.Part == "final" {
		from = folder + "-" + text.Part
	}
	body, err := os.ReadFile(filepath.Join(from, text.File))
	return string(body), err
}
