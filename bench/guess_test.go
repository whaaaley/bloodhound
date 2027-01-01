package main

import (
	"testing"

	"github.com/whaaaley/bloodhound/src/models"
)

func TestGuessesCountsTheFirstTheMakerAndTheSure(t *testing.T) {
	texts := []named{
		{"claude-opus-5-6", []models.Sure{{Model: "claude-opus-5-6", Percent: 90}, {Model: "people", Percent: 10}}},
		{"claude-opus-5-6", []models.Sure{{Model: "claude-sonnet-5-6", Percent: 80}, {Model: "people", Percent: 20}}},
		{"people", []models.Sure{{Model: "gpt-6.2-sol", Percent: 60}, {Model: "people", Percent: 40}}},
		{"people", nil},
	}
	if got, want := guesses("all", texts), "| all | 4 | 25.0% | 50.0% |\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if got, want := guesses("none", nil), "| none | 0 | - | - |\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	// What it was sure of is counted by what it said: claude twice, once rightly.
	want := "| claude | 2 | 85.0% | 50.0% |\n| everything | 2 | 85.0% | 50.0% |\n"
	if got := said(texts); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
