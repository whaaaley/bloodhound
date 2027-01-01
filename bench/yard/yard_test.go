package yard

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"testing"
)

// some gives 400 made-up texts by people and 200 by LLMs, two to a source. LLM says "moreover" in most and "tapestry" in half of them.
func some(name string) []Text {
	var texts []Text
	for i := range 600 {
		llm := i%3 == 0
		body := fmt.Sprintf("The %s boat %d left the harbor with Mara on board. It did not come back before %d that day. She said \"it was late\" and went home.", name, i, 1900+i%90)
		body += strings.Repeat(" The water was calm and the wind came from the north.", i%40)
		if llm && i%4 != 0 {
			body += " Moreover, the sea was calm."
		}
		if llm && i%2 == 0 {
			body += " It was a tapestry of waves."
		}
		if i == 1 {
			body += " Moreover, I was there."
		}
		texts = append(texts, Text{Source: fmt.Sprintf("%s-%d", name, i/6), LLM: llm, Body: body})
	}
	return texts
}

func count(words ...string) Detector {
	return func(s string) float64 {
		n := 0
		for _, w := range words {
			n += strings.Count(strings.ToLower(s), w)
		}
		return float64(n)
	}
}

var (
	limit, tune = some("limit"), some("tune")
	plain       = count("moreover")
	better      = count("moreover", "tapestry")
)

func TestMeasureGivesHitsAndFalseAlarms(t *testing.T) {
	rows := Measure(limit, tune, plain)
	if len(rows) != 4 {
		t.Fatalf("got %d rows, want all texts and three lengths", len(rows))
	}
	all := rows[0]
	if all.People != 400 || all.LLM != 200 || math.Abs(all.Hits.Value-75) > 0.5 || all.False.Value > 1 {
		t.Fatalf("got %+v, want 75%% of 200 hit and at most 1%% of 400", all)
	}
	if all.Hits.Low >= all.Hits.Value || all.Hits.High <= all.Hits.Value || all.Hits.High-all.Hits.Low > 20 {
		t.Fatalf("the range is %+v", all.Hits)
	}
	if n := rows[1].LLM + rows[2].LLM + rows[3].LLM; n != 200 {
		t.Fatalf("the lengths hold %d of 200 texts", n)
	}
}

func TestMeasureGivesTheSameNumbersTwice(t *testing.T) {
	if a, b := Measure(limit, tune, plain), Measure(limit, tune, plain); len(a) == 0 || a[0] != b[0] {
		t.Fatal("two runs differ")
	}
}

func TestABetterDetectorStays(t *testing.T) {
	v := Detectors(limit, tune, plain, better)
	if !v.Kept || v.Gain.Low <= 0 {
		t.Fatalf("got %+v", v)
	}
}

func TestADetectorThatCheatsLoses(t *testing.T) {
	known := map[string]bool{}
	for _, text := range limit {
		known[text.Body] = text.LLM
	}
	cases := map[string]struct {
		d    Detector
		want string
	}{
		"calls everything slop": {func(string) float64 { return 1 }, "finds no more than before"},
		"is as good as before":  {plain, "finds no more than before"},
		"knows the limit's texts": {func(s string) float64 {
			if llm, ok := known[s]; ok && !llm {
				return 0
			}
			return 1
		}, "flags too many people"},
		"flags more of everyone":    {func(s string) float64 { return plain(s) + float64(len(s)%3)/2*float64(boolean(!contains(known, s))) }, "flags too many people"},
		"loses what was found here": {count("tapestry"), "finds less than before"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) { lost(t, Detectors(limit, tune, plain, c.d), c.want) })
	}
}

func contains(m map[string]bool, s string) bool { _, ok := m[s]; return ok }

func boolean(b bool) int {
	if b {
		return 1
	}
	return 0
}

func lost(t *testing.T, v Verdict, want string) {
	t.Helper()
	if v.Kept || !strings.Contains(strings.Join(v.Reasons, "\n"), want) {
		t.Fatalf("want a loss with %q, got %+v", want, v)
	}
}

func TestModelsGivesEachModelARowBesideAllPeople(t *testing.T) {
	texts := some("models")
	for i := range texts {
		if texts[i].LLM {
			texts[i].Model = []string{"alpha", "beta"}[i/3%2]
		}
	}
	got := Models(limit, texts, plain)
	if len(got) != 2 || got[0].Name != "alpha" || got[1].Name != "beta" || got[0].LLM != 100 || got[0].People != 400 {
		t.Fatalf("got %+v", got)
	}
}

func TestMeasureAlsoGivesHitsAtTheSameFalseAlarms(t *testing.T) {
	// Every text of tune scores one more than those that set the limit, so everybody is above it.
	shifted := func(s string) float64 {
		if strings.Contains(s, "tune boat") {
			return plain(s) + 1
		}
		return plain(s)
	}
	all := Measure(limit, tune, shifted)[0]
	if all.Hits.Value != 100 || math.Abs(all.Even.Value-75) > 0.5 {
		t.Fatalf("got %+v", all)
	}
}

func TestADrawWithoutAModelSaysNothingAboutIt(t *testing.T) {
	texts := some("rare")
	for i := range texts {
		texts[i].Model = "common"
	}
	texts = append(texts, Text{Source: "rare", LLM: true, Model: "rare", Body: "Moreover, it was rare."})
	got := Models(limit, texts, plain)
	if got[1].Name != "rare" || got[1].Hits != (Range{100, 100, 100}) {
		t.Fatalf("got %+v", got[1])
	}
}

func TestLimitLetsOneInAHundredPeopleAbove(t *testing.T) {
	texts := []Text{{Source: "model", LLM: true, Body: strings.Repeat("a", 500)}}
	for i := 1; i <= 200; i++ {
		texts = append(texts, Text{Source: strconv.Itoa(i), Body: strings.Repeat("a", i)})
	}
	if got := Limit(texts, func(body string) float64 { return float64(len(body)) }); got != 198 {
		t.Errorf("the limit is %v, not 198", got)
	}
}

func TestADrawWithoutPeopleSetsNoLimit(t *testing.T) {
	score := func(s string) float64 { return map[string]float64{"person": 1, "robot": 0.5, "tune": 0.5}[s] }
	set := []Text{{Source: "a", Body: "person"}, {Source: "b", LLM: true, Body: "robot"}}
	got := Measure(set, []Text{{Source: "c", LLM: true, Body: "tune"}}, score)[0]
	if got.Hits != (Range{}) {
		t.Fatalf("got %q", got.Hits)
	}
	got = Measure(set[1:], []Text{{Source: "c", LLM: true, Body: "tune"}}, score)[0]
	if said := got.Hits.String(); said != " none" || !math.IsNaN(got.Hits.Value) {
		t.Fatalf("got %q", said)
	}
}

func TestRanksCountsPairs(t *testing.T) {
	texts := []Text{{Body: "1"}, {Body: "3"}, {Body: "2", LLM: true}, {Body: "3", LLM: true}}
	// Of the four pairs, 2 beats 1, 3 beats 1, 3 draws with 3, and 2 loses to 3.
	if got := Ranks(texts, func(s string) float64 { return float64(s[0]) }); got != 62.5 {
		t.Errorf("got %v, want 62.5", got)
	}
}
