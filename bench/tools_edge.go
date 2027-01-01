package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// git runs a git command in a project, and gives what it prints.
func git(project string, args ...string) (string, error) {
	out, err := exec.Command("git", append([]string{"-C", project}, args...)...).Output()
	if err != nil {
		return "", fmt.Errorf("git %s in %s: %w", args[0], project, err)
	}
	return strings.TrimSpace(string(out)), nil
}

// tree gives Git's checksum of a project's modules as they lie in its folder, committed or not.
func tree(project, temp string) (string, error) {
	sum := ""
	for _, args := range [][]string{{"read-tree", "HEAD"}, {"add", "--all", "src/modules"}, {"write-tree", "--prefix=src/modules/"}} {
		cmd := exec.Command("git", append([]string{"-C", project}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_INDEX_FILE="+filepath.Join(temp, "index"))
		out, err := cmd.Output()
		if err != nil {
			return "", fmt.Errorf("git %s in %s: %w", args[0], project, err)
		}
		sum = strings.TrimSpace(string(out))
	}
	return sum, nil
}

// at puts a project as it was at a commit into a folder below temp, and leaves a folder that is there as it is.
func at(project, commit, temp string) (string, error) {
	folder := filepath.Join(temp, filepath.Base(project)+"-"+commit)
	if _, err := os.Stat(folder); err == nil {
		return folder, nil
	}
	if err := os.Mkdir(folder, 0o755); err != nil {
		return "", err
	}
	pack := filepath.Join(temp, "pack.tar")
	if _, err := git(project, "archive", "--format=tar", "--output="+pack, commit); err != nil {
		return "", err
	}
	if out, err := exec.Command("tar", "-xf", pack, "-C", folder).CombinedOutput(); err != nil {
		return "", fmt.Errorf("unpacking %s: %s", commit, out)
	}
	return folder, nil
}

// run hands the texts to a program of the project in a folder, and gives back what it prints.
func run(folder, program string, in []byte) ([]byte, error) {
	cmd := exec.Command("go", "run", "./bench/"+program)
	var out, fault bytes.Buffer
	cmd.Dir, cmd.Stdin, cmd.Stdout, cmd.Stderr = folder, bytes.NewReader(in), &out, &fault
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("%s in %s: %s", program, folder, fault.String())
	}
	return out.Bytes(), nil
}

// note adds a line to a file beside the list of texts.
func note(path string, columns ...string) error {
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintln(file, strings.Join(columns, "\t")); err != nil {
		return err
	}
	return file.Close()
}
