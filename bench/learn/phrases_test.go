package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestOnlyWhatManyLLMTextsOfTwoKindsSayIsOverused(t *testing.T) {
	var texts []told
	for i := range 60 {
		topic, kind := fmt.Sprint("topic-", i), []string{"docs", "posts"}[i%2]
		llm := "it lives in the folder. We like boats"
		if kind == "docs" {
			llm += ". Install my package"
		}
		if i == 1 {
			llm += strings.Repeat(". the purple whale", 30)
		}
		texts = append(texts, told{topic, kind, llm, true}, told{topic, kind, "we like boats and the sea", false})
	}
	got := overused(texts)
	if !strings.Contains(got, "lives in the folder\t") {
		t.Errorf("no line for what LLMs say:\n%s", got)
	}
	for _, no := range []string{"we like boats", "purple whale", "install my package", "lives in the\t"} {
		if strings.Contains(got, no) {
			t.Errorf("%q is listed:\n%s", no, got)
		}
	}
}
