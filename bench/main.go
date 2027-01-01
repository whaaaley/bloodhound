// Bench measures cant and recant against each other, as docs/yardstick.md says.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/whaaaley/cant/bench/list"
)

const (
	cant   = "."
	recant = "../recant"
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
	case len(args) == 1 && args[0] == "ask":
		err = ask(*path)
	case len(args) == 2 && args[0] == "outside":
		err = outside(*path, args[1])
	case len(args) == 1 && args[0] == "pairs":
		err = pairs(*path)
	case len(args) == 1 && (args[0] == "sealed" || args[0] == "final"):
		err = look(*path, args[0])
	default:
		err = errors.New("usage: go run ./bench [--list <path>] move <module> | now | pairs | ask | outside <answers> | sealed | final")
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "bench:", err)
		os.Exit(1)
	}
}
