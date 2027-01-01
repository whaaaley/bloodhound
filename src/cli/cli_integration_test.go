package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func run(stdin string, args ...string) (code int, out, problem string) {
	var stdout, stderr bytes.Buffer
	code = Run(args, strings.NewReader(stdin), &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func TestEachTextGetsALine(t *testing.T) {
	file := filepath.Join(t.TempDir(), "letter.md")
	if err := os.WriteFile(file, []byte("Dear Fern, the boat is fixed.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, problem := run("Hello.", file, "-")
	line := `-?\d+\.\d{3}  `
	if want := regexp.MustCompile("^" + line + regexp.QuoteMeta(file) + "\n" + line + "-\n$"); code != 0 || !want.MatchString(out) {
		t.Errorf("exit %d, printed %q and %q, not %s", code, out, problem, want)
	}
}

func TestWhatCannotBeMeasuredSaysWhy(t *testing.T) {
	for _, test := range []struct{ name, arg, want string }{
		{"no file", "", "bloodhound: no file named\nnext: run bloodhound <file>"},
		{"a file that isn't there", "missing.md", "missing.md"},
	} {
		t.Run(test.name, func(t *testing.T) {
			code, out, problem := run("", strings.Fields(test.arg)...)
			if code != 2 || out != "" || !strings.Contains(problem, test.want) {
				t.Errorf("exit %d, printed %q and %q, without %q", code, out, problem, test.want)
			}
		})
	}
}

func TestHelpAndVersion(t *testing.T) {
	for arg, want := range map[string]string{"help": "NAME\n    bloodhound", "--help": "NAME\n    bloodhound", "--version": "bloodhound ", "-v": "bloodhound "} {
		if code, out, _ := run("", arg); code != 0 || !strings.HasPrefix(out, want) {
			t.Errorf("%s: exit %d, printed %q", arg, code, out)
		}
	}
}
