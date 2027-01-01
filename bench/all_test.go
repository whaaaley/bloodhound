package main

import (
	"strings"
	"testing"

	"github.com/whaaaley/bloodhound/bench/yard"
)

func TestOneCallMeasuresEverything(t *testing.T) {
	people := []yard.Text{{Source: "a", Model: "people", Kind: "posts", Body: "I went home."}, {Source: "b", Model: "people", Kind: "docs", Body: "Run it."}}
	llm := yard.Text{Source: "c", Model: "gpt-6.2-sol", Kind: "posts", LLM: true, Body: "Before you start, treat it as a draft."}
	always := func(llm float64) yard.Detector {
		return func(s string) float64 {
			if s == "Before you start, treat it as a draft." {
				return llm
			}
			return 0.5
		}
	}
	said := everything("final", people, append(people, llm), map[string]yard.Detector{"bloodhound": always(1), "other": always(0)})
	for _, want := range []string{"bloodhound", "ranks right 100.0", "other", "ranks right 0.0", "| posts | 1 | 1 |", "| gpt-6.2-sol | 1 |", "1 texts by LLMs, 2 by people"} {
		if !strings.Contains(said, want) {
			t.Errorf("without %q:\n%s", want, said)
		}
	}
	if strings.Contains(said, "on tune") {
		t.Error("people of another part are said to be of tune")
	}
}

func TestEachToolAnswersEveryText(t *testing.T) {
	texts := []string{"one", "two"}
	by, err := tools(texts, []byte(`{"a": [1, 2], "b": [0, 3]}`))
	if err != nil || by["a"]("two") != 2 || by["b"]("one") != 0 {
		t.Errorf("%v, %v", by, err)
	}
	if _, err := tools(texts, []byte(`{"a": [1]}`)); err == nil || !strings.Contains(err.Error(), "a: 1 answers to 2 texts") {
		t.Errorf("a missing answer gives %v", err)
	}
}
