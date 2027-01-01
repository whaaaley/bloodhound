// Bench measures bloodhound, as docs/yardstick.md says.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/whaaaley/bloodhound/bench/list"
)

func main() {
	path := flag.String("list", list.Path(), "the list of texts")
	flag.Parse()
	var err error
	switch args := flag.Args(); {
	case len(args) == 2 && args[0] == "move":
		err = move(*path, args[1])
	case len(args) == 1 && args[0] == "now":
		err = show(*path, "tune")
	case len(args) == 1 && args[0] == "suite":
		err = show(*path, "suite")
	case len(args) == 1 && args[0] == "guess":
		err = guess(*path)
	case len(args) == 1 && args[0] == "kinds":
		err = unseen(*path, byKind)
	case len(args) == 1 && args[0] == "phrases":
		err = unseen(*path, byPhrase)
	case len(args) == 1 && args[0] == "ask":
		err = ask(*path)
	case len(args) == 2 && args[0] == "outside":
		err = outside(*path, args[1])
	case len(args) == 1 && (args[0] == "sealed" || args[0] == "final"):
		err = look(*path, args[0])
	default:
		err = errors.New("usage: go run ./bench [--list <path>] move <module> | now | suite | guess | kinds | phrases | ask | outside <answers> | sealed | final")
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "bench:", err)
		os.Exit(1)
	}
}
