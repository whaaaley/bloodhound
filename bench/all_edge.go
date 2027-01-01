package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"

	"github.com/whaaaley/bloodhound/bench/yard"
)

// whole measures a part in every way, bloodhound beside the detectors that a program runs. The program reads the texts as a JSON list.
func whole(path, part, program string) (string, error) {
	limit, texts, err := load(path, part)
	if err != nil {
		return "", err
	}
	ours, err := reader(".", limit, texts)
	if err != nil {
		return "", err
	}
	all := bodies(limit, texts)
	in, err := question(all)
	if err != nil {
		return "", err
	}
	var out bytes.Buffer
	cmd := exec.Command(program)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = bytes.NewReader(in), &out, os.Stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%s: %w", program, err)
	}
	by, err := tools(all, out.Bytes())
	if err != nil {
		return "", err
	}
	by["bloodhound"] = yard.Detector(ours)
	return everything(part, limit, texts, by), nil
}

func trial(path, program string) error {
	said, err := whole(path, "both", program)
	fmt.Print(said)
	return err
}
