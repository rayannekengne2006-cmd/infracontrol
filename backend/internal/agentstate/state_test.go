package agentstate

import "testing"

func TestNewStateCreatesValidUniqueIdentity(t *testing.T) {
	first, err := newState()
	if err != nil {
		t.Fatal(err)
	}
	second, err := newState()
	if err != nil {
		t.Fatal(err)
	}

	if !validState(first) || !validState(second) {
		t.Fatal("generated agent state is invalid")
	}
	if first.AgentID == second.AgentID || first.Token == second.Token {
		t.Fatal("generated agent identities must be unique")
	}
}
