// Package read goes over a text once and adds up what each of its pieces speaks for.
package read

import (
	_ "embed"
	"encoding/binary"
	"fmt"
	"math"
	"math/bits"
	"slices"
	"sync"

	"github.com/whaaaley/bloodhound/src/clean"
)

// Models is how many models the weights tell apart.
const Models = 13

// A row holds how rare a piece is for the modules, what it speaks for an LLM, and its row among the models or none. That one holds how rare the piece is for the models, and what it speaks for each.
const (
	rowSize   = 12
	modelSize = 2 * (1 + Models)
	none      = math.MaxUint32
)

// What one unit of a whole number is worth: one in ten thousand for the modules, one in a hundred for the models.
const (
	Fine   = 1e4
	Coarse = 1e2
)

// Weights is made by bench/learn from every weights.tsv: the size of the index as a power of two, the number of rows, the two starts, then the index, the rows and those of the models.
//
//go:embed weights.bin
var Weights []byte

const (
	head = 16
	slot = 8
)

// Kind is what the pieces of one kind say together: the words, signs and pairs, or the runs of letters.
type Kind struct {
	LLM    float64
	Speaks [Models]float64
}

// Text is a cleaned text and what its pieces say.
type Text struct {
	Plain       string
	Words, Runs Kind
}

// scratch is kept from text to text, so that a second one takes no new memory.
type scratch struct {
	words, runs []uint64
	counts      []counted
}

// counted is a piece by its row, one higher so that 0 is a free place, and how often it stands in the text.
type counted struct{ row, often uint32 }

var kept = sync.Pool{New: func() any { return new(scratch) }}

// Read gives a text the look of those that the modules learned from, and adds up its pieces.
func Read(text string) Text {
	plain := clean.Text(text)
	s := kept.Get().(*scratch)
	s.words, s.runs = Words(s.words[:0], plain), Runs(s.runs[:0], plain)
	t := Text{plain, s.sum(s.words, start(8)), s.sum(s.runs, start(12))}
	kept.Put(s)
	return t
}

// empty makes room for the pieces of a text, at least twice as much as there are, and gives how much.
func (s *scratch) empty(pieces int) uint32 {
	size := 1 << bits.Len(uint(2*pieces))
	s.counts = slices.Grow(s.counts[:0], size)[:size]
	clear(s.counts)
	return uint32(size)
}

func start(at int) float64 { return float64(int32(binary.LittleEndian.Uint32(Weights[at:]))) / Fine }

// sum weighs each piece by how often it stands there and how rare it is elsewhere. All of one kind have the length 1 together, so a long text counts no more than a short one. Without a known piece it says 0.
func (s *scratch) sum(keys []uint64, start float64) Kind {
	size, count := binary.LittleEndian.Uint32(Weights), int(binary.LittleEndian.Uint32(Weights[4:]))
	index := Weights[head:][:slot<<size]
	rows := Weights[head+slot<<size:][:count*rowSize]
	models := Weights[head+slot<<size+count*rowSize:]
	mask := s.empty(len(keys)) - 1
	for _, key := range keys {
		row, ok := find(index, size, key)
		if !ok {
			continue
		}
		at := row * 0x9e3779b1 >> 7 & mask
		for s.counts[at].row != 0 && s.counts[at].row != row+1 {
			at = (at + 1) & mask
		}
		s.counts[at].row = row + 1
		s.counts[at].often++
	}
	var kind Kind
	module, model := 0.0, 0.0
	for _, piece := range s.counts {
		if piece.row == 0 {
			continue
		}
		row := rows[int(piece.row-1)*rowSize:][:rowSize]
		often := 1 + log(piece.often)
		if rare := often * fine(row); rare != 0 {
			module += rare * rare
			kind.LLM += rare * fine(row[4:])
		}
		if at := binary.LittleEndian.Uint32(row[8:]); at != none {
			row := models[int(at)*modelSize:][:modelSize]
			rare := often * coarse(row) / Coarse
			model += rare * rare
			for i := range kind.Speaks {
				kind.Speaks[i] += rare * coarse(row[2+2*i:])
			}
		}
	}
	if module > 0 {
		kind.LLM = start + kind.LLM/math.Sqrt(module)
	}
	if model > 0 {
		for i := range kind.Speaks {
			kind.Speaks[i] /= Coarse * math.Sqrt(model)
		}
	}
	return kind
}

func fine(row []byte) float64 { return float64(int32(binary.LittleEndian.Uint32(row))) / Fine }

// coarse is not yet divided, since a sum needs that only once.
func coarse(row []byte) float64 { return float64(int16(binary.LittleEndian.Uint16(row))) }

// logs are those of the small numbers, which nearly every piece has.
var logs = func() (all [32]float64) {
	for i := range all {
		all[i] = math.Log(float64(i))
	}
	return all
}()

func log(n uint32) float64 {
	if n < uint32(len(logs)) {
		return logs[n]
	}
	return math.Log(float64(n))
}

// find gives the row of a piece. The top of its key says where in the index it stands, or in the next free place behind, and the rest of the key stands there beside the row.
func find(index []byte, size uint32, key uint64) (row uint32, ok bool) {
	for at := key >> (64 - size); ; at = (at + 1) & (1<<size - 1) {
		place := binary.LittleEndian.Uint64(index[slot*at:])
		if place == 0 {
			return 0, false
		}
		if uint32(place) == uint32(key) {
			return uint32(place>>32) - 1, true
		}
	}
}

// Row is a piece in whole units. One that the models don't know has no Models.
type Row struct {
	Key       uint64
	Rare, LLM int32
	Models    []int16
}

// Pack makes what Weights holds. Two pieces that can't be told apart are an error.
func Pack(rows []Row, words, runs float64) ([]byte, error) {
	size := uint32(bits.Len(uint(len(rows)))) + 1
	index := make([]byte, slot<<size)
	little := binary.LittleEndian
	file := little.AppendUint32(little.AppendUint32(nil, size), uint32(len(rows)))
	for _, start := range []float64{words, runs} {
		file = little.AppendUint32(file, uint32(int32(math.Round(start*Fine))))
	}
	var body, models []byte
	for i, row := range rows {
		if _, ok := find(index, size, row.Key); ok {
			return nil, fmt.Errorf("row %d has the key of another", i)
		}
		at := row.Key >> (64 - size)
		for little.Uint64(index[slot*at:]) != 0 {
			at = (at + 1) & (1<<size - 1)
		}
		little.PutUint64(index[slot*at:], uint64(i+1)<<32|uint64(uint32(row.Key)))
		body = little.AppendUint32(little.AppendUint32(body, uint32(row.Rare)), uint32(row.LLM))
		place := uint32(none)
		if row.Models != nil {
			place = uint32(len(models) / modelSize)
		}
		body = little.AppendUint32(body, place)
		for _, n := range row.Models {
			models = little.AppendUint16(models, uint16(n))
		}
	}
	return slices.Concat(file, index, body, models), nil
}
