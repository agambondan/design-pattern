package accounting

import "testing"

func TestCanTransition(t *testing.T) {
	cases := []struct {
		from JournalState
		to   JournalState
		ok   bool
	}{
		{StateDraft, StateValidated, true},
		{StateValidated, StatePosted, true},
		{StatePosted, StateReversed, true},
		{StateDraft, StatePosted, false},
		{StateValidated, StateDraft, false},
		{StateReversed, StatePosted, false},
	}
	for _, c := range cases {
		if got := CanTransition(c.from, c.to); got != c.ok {
			t.Fatalf("transition %s->%s expected %v got %v", c.from, c.to, c.ok, got)
		}
	}
}
