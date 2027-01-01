// Score gives each text its score. It reads a JSON list of texts and prints a JSON list in the same order, for bloodhound's yardstick.
package main

import (
	"encoding/json"
	"log"
	"os"
	"runtime"
	"sync"

	"github.com/whaaaley/bloodhound/src/kinds"
	"github.com/whaaaley/bloodhound/src/read"
)

func main() {
	log.SetFlags(0)
	log.SetPrefix("score: ")
	var texts []string
	if err := json.NewDecoder(os.Stdin).Decode(&texts); err != nil {
		log.Fatal(err)
	}
	out := make([]float64, len(texts))
	var all sync.WaitGroup
	// Half the processors, so the computer stays usable meanwhile.
	workers := max(1, runtime.NumCPU()/2)
	for w := range workers {
		all.Go(func() {
			for i := w; i < len(texts); i += workers {
				text := read.Read(texts[i])
				out[i] = kinds.Score(text, kinds.Guess(text))
			}
		})
	}
	all.Wait()
	if err := json.NewEncoder(os.Stdout).Encode(out); err != nil {
		log.Fatal(err)
	}
}
