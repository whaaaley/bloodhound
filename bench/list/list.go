// Package list reads the list of texts, and the texts themselves.
package list

import (
	"fmt"
	"hash/fnv"
	"path/filepath"
	"strconv"
	"strings"
)

const head = "file\tpart\tside\tsource\ttopic\tkind\tmodel\tyear\tlicense\twords\tsha256"

// Text is one line of the list.
type Text struct {
	File, Part, Side, Source, Topic, Kind, Model string
	Year                                         int
	License                                      string
	Words                                        int
	SHA256                                       string
}

// Parse reads the list, whose first line names the columns.
func Parse(list string) ([]Text, error) {
	lines := strings.Split(strings.TrimRight(list, "\n"), "\n")
	if lines[0] != head {
		return nil, fmt.Errorf("line 1 has to name the columns: %s", strings.ReplaceAll(head, "\t", " "))
	}
	texts := make([]Text, 0, len(lines)-1)
	for i, line := range lines[1:] {
		text, err := row(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", i+2, err)
		}
		texts = append(texts, text)
	}
	return texts, nil
}

func row(line string) (Text, error) {
	v := strings.Split(line, "\t")
	if len(v) != strings.Count(head, "\t")+1 {
		return Text{}, fmt.Errorf("%d columns", len(v))
	}
	if !filepath.IsLocal(v[0]) {
		return Text{}, fmt.Errorf("%s leaves its folder", v[0])
	}
	year, err := strconv.Atoi(v[7])
	if err != nil {
		return Text{}, fmt.Errorf("the year is %q", v[7])
	}
	words, err := strconv.Atoi(v[9])
	if err != nil {
		return Text{}, fmt.Errorf("the words are %q", v[9])
	}
	return Text{v[0], v[1], v[2], v[3], v[4], v[5], v[6], year, v[8], words, v[10]}, nil
}

// Learns says whether modules may learn from a source of build. The other half sets the limit.
func Learns(source string) bool {
	h := fnv.New32a()
	h.Write([]byte(source))
	return h.Sum32()%2 == 0
}
