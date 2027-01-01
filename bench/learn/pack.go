package main

import (
	"cmp"
	"math"
	"slices"
	"strings"

	"github.com/whaaaley/bloodhound/src/read"
)

// pack makes the weights that bloodhound starts with from the lists a person can read: those of grams and letters, and that of the models.
func pack(grams, letters, models string) ([]byte, error) {
	rows := map[string]*read.Row{}
	row := func(piece string) *read.Row {
		if rows[piece] == nil {
			rows[piece] = &read.Row{Key: key(piece)}
		}
		return rows[piece]
	}
	var starts [2]float64
	for i, list := range []struct{ mark, file string }{{wordMark, grams}, {runMark, letters}} {
		head, rest, _ := strings.Cut(list.file, "\n")
		start, err := numbers([]string{head})
		if err != nil {
			return nil, err
		}
		starts[i] = start[0]
		for line := range strings.Lines(rest) {
			v := strings.Split(strings.TrimSuffix(line, "\n"), "\t")
			n, err := numbers(v[1:])
			if err != nil {
				return nil, err
			}
			r := row(list.mark + v[0])
			r.Rare, r.LLM = int32(math.Round(n[0]*read.Fine)), int32(math.Round(n[1]*read.Fine))
		}
	}
	for line := range strings.Lines(models) {
		v := strings.Split(strings.TrimSuffix(line, "\n"), "\t")
		n, err := numbers(v[1:])
		if err != nil {
			return nil, err
		}
		r := row(v[0])
		for _, one := range n {
			r.Models = append(r.Models, int16(math.Round(one*read.Coarse)))
		}
	}
	all := make([]read.Row, 0, len(rows))
	for _, r := range rows {
		all = append(all, *r)
	}
	slices.SortFunc(all, func(a, b read.Row) int { return cmp.Compare(a.Key, b.Key) })
	return read.Pack(all, starts[0], starts[1])
}

// key is the one that package read finds the piece by. A pair comes behind its two words.
func key(piece string) uint64 {
	mark, rest := piece[:1], piece[1:]
	if mark == runMark {
		return read.Run(rest)
	}
	keys := read.Words(nil, rest)
	return keys[len(keys)-1]
}
