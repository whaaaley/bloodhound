package main

import (
	"encoding/json"
	"fmt"
)

// question is how a program of either tool gets its texts.
func question(texts []string) []byte {
	in, _ := json.Marshal(texts)
	return in
}

// answers pairs each text with what the program said to it.
func answers[T any](texts []string, out []byte) (map[string]T, error) {
	var said []T
	if err := json.Unmarshal(out, &said); err != nil {
		return nil, err
	}
	if len(said) != len(texts) {
		return nil, fmt.Errorf("%d answers to %d texts", len(said), len(texts))
	}
	by := make(map[string]T, len(texts))
	for i, text := range texts {
		by[text] = said[i]
	}
	return by, nil
}
