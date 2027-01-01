package cli

import (
	"bytes"
	"encoding/json"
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

func letter(t *testing.T) string {
	t.Helper()
	file := filepath.Join(t.TempDir(), "letter.md")
	if err := os.WriteFile(file, []byte("Dear Fern, the boat is fixed.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return file
}

func TestEachTextGetsItsScoreAndItsModels(t *testing.T) {
	file := letter(t)
	code, out, problem := run("Hello.", file, "-")
	part := func(name string) string {
		return `[+-]\d+\.\d{3}  (docs|posts|articles|papers|stories)  ` + regexp.QuoteMeta(name) + `\n( {4}[ \d]{2}\d%  [a-z0-9.-]+\n){14}`
	}
	if want := regexp.MustCompile("^" + part(file) + part("-") + "$"); code != 0 || !want.MatchString(out) {
		t.Errorf("exit %d, printed %q and %q, not %s", code, out, problem, want)
	}
}

func TestTheREADMEShowsWhatTheExampleGets(t *testing.T) {
	page, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	text, err := os.ReadFile("../../examples/rope.txt")
	if err != nil {
		t.Fatal(err)
	}
	_, out, _ := run(string(text), "-")
	out = strings.Replace(out, "  -\n", "  examples/rope.txt\n", 1)
	first := strings.Join(strings.SplitAfter(out, "\n")[:5], "")
	for _, want := range []string{strings.TrimSpace(string(text)), first} {
		if !strings.Contains(string(page), want) {
			t.Errorf("the README doesn't show %q", want)
		}
	}
}

func TestJSONHoldsAListForEachText(t *testing.T) {
	file := letter(t)
	code, out, problem := run("", "--json", file, "-")
	var got []struct {
		File   string
		Score  float64
		Models []struct {
			Model string
			Sure  float64
		}
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil || code != 0 || len(got) != 2 {
		t.Fatalf("exit %d, %v, printed %q and %q", code, err, out, problem)
	}
	if got[0].File != file || len(got[0].Models) != 14 || got[0].Models[0].Sure <= 0 {
		t.Errorf("the letter: %+v", got[0])
	}
	if got[1].File != "-" || got[1].Models == nil || len(got[1].Models) != 0 {
		t.Errorf("the empty text: %+v", got[1])
	}
}

func TestEachTextIsScoredByItsKind(t *testing.T) {
	type said struct {
		Kind  string
		Score float64
	}
	ask := func(args ...string) said {
		code, out, problem := run("The server reads its settings from one file. Each line holds a key and a value.\n", append([]string{"--json"}, args...)...)
		var got []said
		if err := json.Unmarshal([]byte(out), &got); err != nil || code != 0 || len(got) != 1 {
			t.Fatalf("exit %d, %v, printed %q and %q", code, err, out, problem)
		}
		return got[0]
	}
	docs, stories := ask("--kind", "docs", "-"), ask("--kind", "stories", "-")
	if docs.Kind != "docs" || stories.Kind != "stories" || docs.Score == stories.Score {
		t.Errorf("as docs %+v, as stories %+v", docs, stories)
	}
	if found := ask("-"); found.Kind == "" {
		t.Errorf("no kind was found: %+v", found)
	}
}

func TestPhrasesAreNamedWithTheirLine(t *testing.T) {
	const text = "Hello.\n\nThere are a few things to do.\n"
	code, out, problem := run(text, "--phrases", "-")
	if want := regexp.MustCompile(`(?m)^-:3:\d+  \S.*  \d+ times as often$`); code != 0 || !want.MatchString(out) {
		t.Errorf("exit %d, printed %q and %q, not %s", code, out, problem, want)
	}
	code, out, problem = run(text, "--json", "--phrases", "-")
	var got []struct {
		Phrases []struct {
			Line   int
			Phrase string
		}
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil || code != 0 || len(got) != 1 || len(got[0].Phrases) == 0 || got[0].Phrases[0].Line != 3 {
		t.Errorf("exit %d, %v, printed %q and %q", code, err, out, problem)
	}
}

func TestWhatCannotBeMeasuredSaysWhy(t *testing.T) {
	for _, test := range []struct{ name, arg, want string }{
		{"no file", "", "bloodhound: no file named\nnext: run bloodhound <file>"},
		{"no file beside --json", "--json", "bloodhound: no file named"},
		{"a kind that isn't known", "--kind poems letter.md", "bloodhound: no kind is called poems\nnext: name docs, posts, articles, papers or stories"},
		{"no kind after --kind", "--kind", "bloodhound: --kind needs a name\nnext: name docs, posts, articles, papers or stories"},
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
