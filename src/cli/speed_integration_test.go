package cli

import (
	"io"
	"os/exec"
	"path/filepath"
	"testing"
)

func BenchmarkShort(b *testing.B) { score(b, "testdata/short.md") }

func BenchmarkLong(b *testing.B) { score(b, "testdata/long.md") }

func score(b *testing.B, file string) {
	Run([]string{file}, nil, io.Discard, io.Discard)
	b.ReportAllocs()
	for b.Loop() {
		if code := Run([]string{file}, nil, io.Discard, io.Discard); code != 0 {
			b.Fatalf("exit %d", code)
		}
	}
}

// BenchmarkStart is what a pipeline pays for one short text, with the start of the program.
func BenchmarkStart(b *testing.B) {
	program := filepath.Join(b.TempDir(), "bloodhound")
	if out, err := exec.Command("go", "build", "-o", program, "../..").CombinedOutput(); err != nil {
		b.Fatalf("%v: %s", err, out)
	}
	for b.Loop() {
		if err := exec.Command(program, "testdata/short.md").Run(); err != nil {
			b.Fatal(err)
		}
	}
}
