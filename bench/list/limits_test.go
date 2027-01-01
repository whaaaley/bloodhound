package list

import "testing"

func TestPagesOfOneProjectHaveOneRole(t *testing.T) {
	if RoleOf("docs-owner-boat-1a2b3c") != RoleOf("docs-owner-boat-4d5e6f") {
		t.Error("two pages of one project have different roles")
	}
	seen := map[Role]bool{}
	for _, topic := range []string{"answer-a-1", "answer-a-2", "answer-a-3", "answer-a-4", "answer-a-5", "answer-a-6", "answer-a-7", "answer-a-8", "answer-a-9"} {
		seen[RoleOf(topic)] = true
	}
	if len(seen) != 3 {
		t.Errorf("nine answers have %d roles, not 3", len(seen))
	}
}
