package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"
	"testing"
)

// made holds a made-up set: its list and what each file says.
type made struct {
	list  []Text
	files map[string]string
}

// fair gives a set that the check has nothing against: 40 topics in each part, and each side says the same.
func fair() *made {
	m := &made{files: map[string]string{}}
	for _, part := range []string{"build", "tune", "sealed", "final"} {
		for i := range 40 {
			kind, model := "news", "alpha"
			if own := map[string][2]string{"sealed": {"letter", "omega"}, "final": {"speech", "delta"}}[part]; own[0] != "" && i%2 == 0 {
				kind, model = own[0], own[1]
			}
			topic := fmt.Sprintf("%s-%d", part, i)
			body := strings.Repeat("The boat left the harbor at noon. ", 10+i%7) + topic + "."
			m.add(Text{File: topic + "-people.txt", Part: part, Side: "people", Source: "author-" + topic, Topic: topic, Kind: kind, Model: "-", Year: 2019}, body)
			m.add(Text{File: topic + "-ai.txt", Part: part, Side: "ai", Source: "author-" + topic, Topic: topic, Kind: kind, Model: model, Year: 2026}, "Yes. "+body)
		}
	}
	return m
}

func (m *made) add(text Text, body string) {
	m.list = append(m.list, text)
	m.write(len(m.list)-1, body)
}

// write gives a text another body, and a list line that is right about it.
func (m *made) write(at int, body string) {
	text := &m.list[at]
	text.Words, text.SHA256 = len(strings.Fields(body)), fmt.Sprintf("%x", sha256.Sum256([]byte(body)))
	m.files[text.File] = body
}

func (m *made) read(text Text) (string, error) {
	body, ok := m.files[text.File]
	if !ok {
		return "", errors.New("no such file")
	}
	return body, nil
}

// each changes the body of every text by AI in one part.
func (m *made) each(part string, change func(string) string) {
	for i, text := range m.list {
		if text.Part == part && text.Side == "ai" {
			m.write(i, change(m.files[text.File]))
		}
	}
}

func TestCheckTakesAFairSet(t *testing.T) {
	m := fair()
	if got := check(m.list, m.read); len(got) != 0 {
		t.Fatalf("a fair set was refused: %q", got)
	}
}

func TestCheckRefuses(t *testing.T) {
	// The texts of build stand first in the list, people's before AI's, and those of tune start at 80.
	cases := map[string]struct {
		spoil func(*made)
		want  string
	}{
		"a source in two parts":   {func(m *made) { m.list[80].Source = m.list[0].Source }, "source author-build-0 stands in build and tune"},
		"a topic in two parts":    {func(m *made) { m.list[80].Topic = m.list[0].Topic }, "topic build-0 stands in build and tune"},
		"people's text from 2022": {func(m *made) { m.list[0].Year = 2022 }, "build-0-people.txt is by people and from 2022"},
		"a changed file":          {func(m *made) { m.files["build-0-people.txt"] += " More." }, "build-0-people.txt is not the file the list names"},
		"a missing file":          {func(m *made) { delete(m.files, "build-0-people.txt") }, "build-0-people.txt: no such file"},
		"a wrong count of words":  {func(m *made) { m.list[0].Words++ }, "build-0-people.txt has 71 words, not 72"},
		"the same text twice":     {func(m *made) { m.write(2, m.files[m.list[0].File]) }, "build-1-people.txt says the same as build-0-people.txt"},
		"an unknown part":         {func(m *made) { m.list[0].Part = "test" }, "build-0-people.txt is in no part: test"},
		"an unknown side":         {func(m *made) { m.list[0].Side = "robot" }, "build-0-people.txt is on no side: robot"},
		"a kind on one side":      {func(m *made) { m.kind("build", "ai", 40, "story") }, "build: ai alone has story"},
		"far more of a kind":      {func(m *made) { m.kind("build", "ai", 30, "story"); m.kind("build", "people", 4, "story") }, "build: story is 10% of people and 75% of ai"},
		"longer texts by AI":      {func(m *made) { m.each("tune", func(s string) string { return s + strings.Repeat(" So it did.", 12) }) }, "tune: words tell the sides apart"},
		"headings by AI alone":    {func(m *made) { m.each("tune", func(s string) string { return "# Boats\n\n" + s }) }, "tune: headings tell the sides apart"},
		"lists by AI alone":       {func(m *made) { m.each("tune", func(s string) string { return s + "\n\n- It left." }) }, "tune: list lines tell the sides apart"},
		"bold by AI alone":        {func(m *made) { m.each("tune", func(s string) string { return s + "\n\n**It left.**" }) }, "tune: bold tells the sides apart"},
		"spaces before commas":    {func(m *made) { m.each("tune", func(s string) string { return strings.ReplaceAll(s, ".", " .") }) }, "tune: spaces before a comma or period tell the sides apart"},
		"texts cut off":           {func(m *made) { m.each("tune", func(s string) string { return s + " And then the" }) }, "tune: an end without a period tells the sides apart"},
		"curly quotes":            {func(m *made) { m.each("sealed", func(s string) string { return s + " It wasn’t late." }) }, "sealed: curly quotes tell the sides apart"},
		"more paragraphs by AI":   {func(m *made) { m.each("tune", func(s string) string { return strings.ReplaceAll(s, ". ", ".\n\n") }) }, "tune: paragraphs tell the sides apart"},
		"one country's spelling": {func(m *made) {
			m.each("tune", func(s string) string { return strings.ReplaceAll(s, "harbor", "harbour") })
		}, "tune: British spellings tell the sides apart"},
		"links in one kind alone":  {func(m *made) { m.letters() }, "sealed, letter: links tell the sides apart"},
		"quoted lines":             {func(m *made) { m.each("tune", func(s string) string { return "> " + s }) }, "tune: quoted lines tell the sides apart"},
		"italics":                  {func(m *made) { m.each("tune", func(s string) string { return "*So* it was. " + s }) }, "tune: italics tell the sides apart"},
		"tables and formulas":      {func(m *made) { m.each("tune", func(s string) string { return s + "\n\n| $x$ | 1 |." }) }, "tune: tables and formulas tell the sides apart"},
		"figures on one side":      {func(m *made) { m.each("tune", func(s string) string { return "In 1997, 30 of 41 left. " + s }) }, "tune: numbers tell the sides apart"},
		"a topic of AI's alone":    {func(m *made) { m.list[1].Topic = "ships" }, "build-0-ai.txt has no text by people on its topic, ships"},
		"nothing of its own":       {func(m *made) { m.alike() }, "sealed has no model of its own"},
		"no kind of its own":       {func(m *made) { m.alike() }, "sealed has no kind of its own"},
		"a last part like sealed":  {func(m *made) { m.kind("final", "people", 40, "letter"); m.kind("final", "ai", 40, "letter") }, "final has no kind of its own"},
		"a part without one side":  {func(m *made) { m.list = m.list[:1] }, "build has no text by ai"},
		"a list without any texts": {func(m *made) { m.list = nil }, "the list is empty"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			m := fair()
			c.spoil(m)
			got := strings.Join(check(m.list, m.read), "\n")
			if !strings.Contains(got, c.want) {
				t.Fatalf("want %q in:\n%s", c.want, got)
			}
		})
	}
}

// letters gives people's sealed letters a link and AI's sealed news one, so that the whole part looks even.
func (m *made) letters() {
	for i, text := range m.list {
		if text.Part == "sealed" && (text.Kind == "letter") == (text.Side == "people") {
			m.write(i, "See https://example.com. "+m.files[text.File])
		}
	}
}

// kind turns the first texts of one side into another kind.
func (m *made) kind(part, side string, count int, kind string) {
	for i, text := range m.list {
		if text.Part == part && text.Side == side && count > 0 {
			m.list[i].Kind = kind
			count--
		}
	}
}

// alike takes from the sealed part what it has alone.
func (m *made) alike() {
	for i := range m.list {
		m.list[i].Kind = "news"
		if m.list[i].Side == "ai" {
			m.list[i].Model = "alpha"
		}
	}
}

func TestParseReadsTheList(t *testing.T) {
	head := "file\tpart\tside\tsource\ttopic\tkind\tmodel\tyear\tlicense\twords\tsha256\n"
	got, err := parse(head + "a.txt\tbuild\tpeople\tKim\tboats\tnews\t-\t2019\tMIT\t12\tabc\n")
	want := Text{"a.txt", "build", "people", "Kim", "boats", "news", "-", 2019, "MIT", 12, "abc"}
	if err != nil || len(got) != 1 || got[0] != want {
		t.Fatalf("got %+v, %v", got, err)
	}
	for name, list := range map[string]string{
		"another head":                  "file\tpart\n",
		"a short line":                  head + "a.txt\tbuild\n",
		"a wrong year":                  head + "a.txt\tbuild\tpeople\tKim\tboats\tnews\t-\tsoon\tMIT\t12\tabc\n",
		"a wrong count":                 head + "a.txt\tbuild\tpeople\tKim\tboats\tnews\t-\t2019\tMIT\tfew\tabc\n",
		"a path that leaves its folder": head + "../a.txt\tbuild\tpeople\tKim\tboats\tnews\t-\t2019\tMIT\t12\tabc\n",
	} {
		if _, err := parse(list); err == nil {
			t.Errorf("%s was taken", name)
		}
	}
}

func TestFewAsksForEnoughTextsOfEachSide(t *testing.T) {
	m := fair()
	got := few(m.list, map[string]int{"people": 40, "ai": 41})
	want := []string{"build has 40 texts by ai, not 41", "tune has 40 texts by ai, not 41", "sealed has 40 texts by ai, not 41", "final has 40 texts by ai, not 41"}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got %q", got)
	}
}

func TestTableHasALineForEachMarkOfEachKind(t *testing.T) {
	m := fair()
	bodies := make([]string, len(m.list))
	for i, text := range m.list {
		bodies[i] = m.files[text.File]
	}
	got := table(m.list, bodies)
	if want := 6 * len(marks); len(got) != want {
		t.Fatalf("got %d lines, want %d", len(got), want)
	}
	if want := "build, news     words                                    15 of  46 points"; got[0] != want {
		t.Fatalf("got  %q\nwant %q", got[0], want)
	}
}
