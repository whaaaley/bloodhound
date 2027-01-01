package list

import (
	"os"
	"path/filepath"
	"strings"
)

// Path is where the maintainer's list stands, or one in this folder for somebody without a home.
func Path() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "texts.tsv"
	}
	return filepath.Join(home, ".local/share/bloodhound/texts.tsv")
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

// Suite reads what each model wrote, from suite/<model>/<topic>.txt beside the list.
func Suite(path string) ([]Written, error) { return written(path, "suite") }

// Limits reads the people's texts that set the limits alone, from limits/<kind>/<topic>.txt beside the list.
func Limits(path string) ([]Written, error) { return written(path, "limits") }

func written(path, set string) ([]Written, error) {
	files, err := filepath.Glob(filepath.Join(filepath.Dir(path), set, "*", "*.txt"))
	if err != nil {
		return nil, err
	}
	all := make([]Written, len(files))
	for i, file := range files {
		body, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		folder, name := filepath.Split(file)
		all[i] = Written{Model(filepath.Base(folder)), strings.TrimSuffix(name, ".txt"), string(body)}
	}
	return all, nil
}
