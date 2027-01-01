package clean

import "testing"

func TestTextLooksAsTheTextsCantLearnedFrom(t *testing.T) {
	for name, c := range map[string]struct{ text, want string }{
		"typed and set quotes":    {"“It’s fine…” she said", "\"It's fine...\" she said\n"},
		"badges":                  {"# Boat\n\n[![CI](https://a.b/c.svg)](https://a.b) ![logo](x.png)\n\nIt floats.", "# Boat\n\nIt floats.\n"},
		"links":                   {"Read [the docs](https://a.b/c) and [more][1].\n\n[1]: https://a.b", "Read the docs and more.\n"},
		"tags and comments":       {"<p align=\"center\">A <b>boat</b></p><!-- to do -->", "A boat\n"},
		"wrapped lines":           {"One line\ngoes on here.\n\n- a point\n- another", "One line goes on here.\n\n- a point\n- another\n"},
		"underlined headings":     {"Boat\n====\n\nParts\n-----\n\nA keel.", "# Boat\n\n## Parts\n\nA keel.\n"},
		"stars as points":         {"* one\n* two", "- one\n- two\n"},
		"dashes":                  {"It was late -- she left — alone.", "It was late—she left—alone.\n"},
		"spaces":                  {"Two  spaces , and a\u00a0hard one .", "Two spaces, and a hard one.\n"},
		"fenced code stays":       {"~~~go\na  :=  \"<b>\"\n~~~", "```\na  :=  \"<b>\"\n```\n"},
		"code set in by 4 spaces": {"Run it:\n\n    go  run .\n\nDone.", "Run it:\n\n```\ngo  run .\n```\n\nDone.\n"},
		"code on one line":        {"```go run .```\n\nA [link](b).", "```go run .```\n\nA link.\n"},
		"Windows line ends":       {"One.\r\n\r\nTwo.\r\n", "One.\n\nTwo.\n"},
	} {
		t.Run(name, func(t *testing.T) {
			got := Text(c.text)
			if got != c.want {
				t.Fatalf("got  %q\nwant %q", got, c.want)
			}
			if again := Text(got); again != got {
				t.Fatalf("cleaned twice it is %q", again)
			}
		})
	}
}
