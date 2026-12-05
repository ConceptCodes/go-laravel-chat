package services

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func TestParseFollowUps(t *testing.T) {
	data, err := json.Marshal([]string{
		"  How much would it cost?  ",
		"HOW MUCH WOULD IT COST?",
		strings.Repeat("é", 101),
		"",
		"What changes with annual billing?",
		"Which limits apply?",
		"What should I measure?",
	})
	if err != nil {
		t.Fatal(err)
	}
	got := parseFollowUps("```json\n" + string(data) + "\n```")
	want := []string{"How much would it cost?", "What changes with annual billing?", "Which limits apply?"}
	if !slices.Equal(got, want) {
		t.Fatalf("follow-ups = %q, want %q", got, want)
	}
	if got := parseFollowUps(`{"question":"What should I measure?"}`); len(got) != 0 {
		t.Fatalf("expected malformed output to yield no suggestions, got %q", got)
	}
}
