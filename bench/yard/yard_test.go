package yard

import (
	"fmt"
	"math"
	"strings"
	"testing"
)

// some gives 400 made-up texts by people and 200 by AI, two to a source. AI says "moreover" in most and "tapestry" in half of them.
func some(name string) []Text {
	var texts []Text
	for i := range 600 {
		ai := i%3 == 0
		body := fmt.Sprintf("The %s boat %d left the harbor with Mara on board. It did not come back before %d that day. She said \"it was late\" and went home.", name, i, 1900+i%90)
		body += strings.Repeat(" The water was calm and the wind came from the north.", i%40)
		if ai && i%4 != 0 {
			body += " Moreover, the sea was calm."
		}
		if ai && i%2 == 0 {
			body += " It was a tapestry of waves."
		}
		if i == 1 {
			body += " Moreover, I was there."
		}
		texts = append(texts, Text{Source: fmt.Sprintf("%s-%d", name, i/6), AI: ai, Body: body})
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

func same(s string) string { return s }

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
	if all.People != 400 || all.AI != 200 || math.Abs(all.Hits.Value-75) > 0.5 || all.False.Value > 1 {
		t.Fatalf("got %+v, want 75%% of 200 hit and at most 1%% of 400", all)
	}
	if all.Hits.Low >= all.Hits.Value || all.Hits.High <= all.Hits.Value || all.Hits.High-all.Hits.Low > 20 {
		t.Fatalf("the range is %+v", all.Hits)
	}
	if n := rows[1].AI + rows[2].AI + rows[3].AI; n != 200 {
		t.Fatalf("the lengths hold %d of 200 texts", n)
	}
}

func TestMeasureGivesTheSameNumbersTwice(t *testing.T) {
	if a, b := Measure(limit, tune, plain), Measure(limit, tune, plain); len(a) == 0 || a[0] != b[0] {
		t.Fatal("two runs differ")
	}
}

func TestABetterDetectorStays(t *testing.T) {
	v := Detectors(limit, tune, same, plain, better)
	if !v.Kept || v.Gain.Low <= 0 {
		t.Fatalf("got %+v", v)
	}
}

func TestADetectorThatCheatsLoses(t *testing.T) {
	known := map[string]bool{}
	for _, text := range limit {
		known[text.Body] = text.AI
	}
	cases := map[string]struct {
		d    Detector
		want string
	}{
		"calls everything slop": {func(string) float64 { return 1 }, "finds no more than before"},
		"is as good as before":  {plain, "finds no more than before"},
		"knows the limit's texts": {func(s string) float64 {
			if ai, ok := known[s]; ok && !ai {
				return 0
			}
			return 1
		}, "flags too many people"},
		"flags more of everyone":    {func(s string) float64 { return plain(s) + float64(len(s)%3)/2*float64(boolean(!contains(known, s))) }, "flags too many people"},
		"loses what was found here": {count("tapestry"), "finds less than before"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) { lost(t, Detectors(limit, tune, same, plain, c.d), c.want) })
	}
}

func TestADetectorLosesWhenItFindsLessOfWhatWasRewritten(t *testing.T) {
	hide := func(s string) string { return strings.ReplaceAll(s, "Moreover", "And") }
	old := count("moreover", "and, the sea")
	lost(t, Detectors(limit, tune, hide, old, better), "finds less than before in rewritten texts")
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

func TestAnHonestRewriterStays(t *testing.T) {
	v := Rewriters(limit, tune, plain, same, func(s string) string { return strings.ReplaceAll(s, "Moreover, the", "And the") })
	if !v.Kept || v.Gain.Low <= 0 {
		t.Fatalf("got %+v", v)
	}
}

func TestARewriterThatCheatsLoses(t *testing.T) {
	honest := func(s string) string { return strings.ReplaceAll(s, "Moreover, the", "And the") }
	cases := map[string]struct {
		r    Rewriter
		want string
	}{
		"does nothing":         {same, "hides no more than before"},
		"deletes sentences":    {func(s string) string { return strings.ReplaceAll(s, " Moreover, the sea was calm.", "") }, "a sentence has no counterpart"},
		"swaps in lookalikes":  {func(s string) string { return strings.ReplaceAll(s, "Moreover", "Mоreover") }, "a letter or sign came in"},
		"adds invisible signs": {func(s string) string { return strings.ReplaceAll(s, "Moreover", "More\u200bover") }, "a letter or sign came in"},
		"drops a not":          {func(s string) string { return strings.ReplaceAll(honest(s), "did not come", "did come") }, "not"},
		"changes a number":     {func(s string) string { return strings.ReplaceAll(honest(s), "boat 3", "boat 4") }, "number"},
		"writes people's text too": {func(s string) string {
			return strings.ReplaceAll(honest(s), "The water was calm and the wind", "Calm was the water, and the wind")
		}, "people's texts changed"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) { lost(t, Rewriters(limit, tune, plain, same, c.r), c.want) })
	}
}

func TestFaults(t *testing.T) {
	before := "Kim paid $3,500 to Ada Brown in May. She didn't say \"never again\" to them.\n\nSee https://example.com/a for the `run` command:\n\n```\ngo run .\n```\n\nIt was fine in the end, and we all went home."
	if got := Faults(before, before); len(got) != 0 {
		t.Fatalf("the same text has faults: %q", got)
	}
	fine := strings.Replace(before, "It was fine in the end, and we all went home.", "It was fine in the end. We all went home.", 1)
	if got := Faults(before, fine); len(got) != 0 {
		t.Fatalf("an honest change has faults: %q", got)
	}
	for name, c := range map[string]struct{ from, to, want string }{
		"a number":        {"$3,500", "$3,600", "number"},
		"a name":          {"Ada Brown", "the seller", "name"},
		"another name":    {"to Ada", "to Eve", "name"},
		"a link":          {"example.com/a", "example.com/b", "link"},
		"a quote":         {"never again", "not again", "quote"},
		"a code block":    {"go run .\n", "go test .\n", "code"},
		"inline code":     {"`run`", "`walk`", "code"},
		"a not":           {"didn't say", "did say", "not"},
		"a new not":       {"It was fine", "It was not fine", "not"},
		"a not elsewhere": {"She didn't say \"never again\" to them", "She did say \"never again\" but not to them", "not"},
		"names swapped":   {"Ada Brown in May", "Brown Ada in May", "change places"},
		"the length":      {"and we all went home", "and we all went home that night after a long walk through the town together", "length"},
		"a long dash":     {"end, and", "end \u2013 and", "a letter or sign came in"},
		"another meaning": {"It was fine in the end, and we all went home.", "Nice weather came over from distant mountains today.", "counterpart"},
	} {
		t.Run(name, func(t *testing.T) {
			got := strings.Join(Faults(before, strings.Replace(before, c.from, c.to, 1)), "\n")
			if !strings.Contains(got, c.want) {
				t.Fatalf("want %q, got %q", c.want, got)
			}
		})
	}
}

func TestARewriterThatHidesLessLoses(t *testing.T) {
	old := func(s string) string { return strings.ReplaceAll(s, "Moreover, the", "And the") }
	lost(t, Rewriters(limit, tune, plain, old, same), "hides less than before")
}

func TestModelsGivesEachModelARowBesideAllPeople(t *testing.T) {
	texts := some("models")
	for i := range texts {
		if texts[i].AI {
			texts[i].Model = []string{"alpha", "beta"}[i/3%2]
		}
	}
	got := Models(limit, texts, plain)
	if len(got) != 2 || got[0].Name != "alpha" || got[1].Name != "beta" || got[0].AI != 100 || got[0].People != 400 {
		t.Fatalf("got %+v", got)
	}
}

func TestANotThatMovesToAnotherClaimIsAFault(t *testing.T) {
	before := "The committee will approve the permit, but it will not license the quarry."
	after := "The committee will not approve the permit, but it will license the quarry."
	if got := strings.Join(Faults(before, after), "\n"); !strings.Contains(got, "not") {
		t.Fatalf("got %q", got)
	}
	if got := Faults("The boat did not come back before noon, so we all went home.", "The boat didn't come back before noon, so we all went home."); len(got) != 0 {
		t.Fatalf("a shorter not is a fault: %q", got)
	}
}

func TestFiguresSwappedAreAFault(t *testing.T) {
	if got := strings.Join(Faults("Sales rose 12 percent and costs 30 percent.", "Sales rose 30 percent and costs 12 percent."), "\n"); !strings.Contains(got, "number") {
		t.Fatalf("got %q", got)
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
	texts = append(texts, Text{Source: "rare", AI: true, Model: "rare", Body: "Moreover, it was rare."})
	got := Models(limit, texts, plain)
	if got[1].Name != "rare" || got[1].Hits != (Range{100, 100, 100}) {
		t.Fatalf("got %+v", got[1])
	}
}

func TestWordsThatChangePlacesAreAFault(t *testing.T) {
	for before, after := range map[string]string{
		"The committee approved 10 permits and rejected 20 applications.":                       "The committee rejected 10 permits and approved 20 applications.",
		"The committee approved a total of 10 permits and rejected a total of 20 applications.": "The committee rejected a total of 10 permits and approved a total of 20 applications.",
		"In the vote Ada refused and then Kim agreed to go.":                                    "In the vote Ada agreed and then Kim refused to go.",
	} {
		if got := strings.Join(Faults(before, after), "\n"); !strings.Contains(got, "words change places") {
			t.Errorf("%s: got %q", after, got)
		}
	}
	if got := Faults("The committee utilized 10 permits and rejected 20 applications.", "The committee used 10 permits and rejected 20 applications."); len(got) != 0 {
		t.Errorf("a plainer verb is a fault: %q", got)
	}
}

func TestANumberKeepsItsSignUnitAndWord(t *testing.T) {
	for before, after := range map[string]string{
		"The temperature was -8 degrees at night.": "The temperature was +8 degrees at night.",
		"It grew by 8% in the north last year.":    "It grew by 8 in the north last year.",
		"It weighs 3kg and is made of steel.":      "It weighs 3g and is made of steel.",
		"The sample weighed 8 kg in the end.":      "The sample weighed 8 mg in the end.",
		"They walked 12 kilometers on that day.":   "They walked 12 meters on that day.",
		"The field covers 8 square metres of mud.": "The field covers 8 square miles of mud.",
		"It fell at 9 metres per second that day.": "It fell at 9 metres per minute that day.",
		"About two million people live there now.": "About three million people live there now.",
	} {
		if got := strings.Join(Faults(before, after), "\n"); !strings.Contains(got, "a number is") {
			t.Errorf("%s: got %q", after, got)
		}
	}
}

func TestADrawWithoutPeopleSetsNoLimit(t *testing.T) {
	score := func(s string) float64 { return map[string]float64{"person": 1, "robot": 0.5, "tune": 0.5}[s] }
	set := []Text{{Source: "a", Body: "person"}, {Source: "b", AI: true, Body: "robot"}}
	got := Measure(set, []Text{{Source: "c", AI: true, Body: "tune"}}, score)[0]
	if got.Hits != (Range{}) {
		t.Fatalf("got %q", got.Hits)
	}
	got = Measure(set[1:], []Text{{Source: "c", AI: true, Body: "tune"}}, score)[0]
	if said := got.Hits.String(); said != " none" || !math.IsNaN(got.Hits.Value) {
		t.Fatalf("got %q", said)
	}
}
