package accounting

import "testing"

func TestEngineReverseEntry(t *testing.T) {
	e := NewEngine()
	draft := JournalDraft{TenantID: "t1", DocRef: "DOC-1", Lines: []JournalLine{{AccountCode: "1000", Debit: 100}, {AccountCode: "4000", Credit: 100}}}
	created, _, err := e.CreateDraft(draft)
	if err != nil {
		t.Fatalf("create draft: %v", err)
	}
	entry, _, _, err := e.Post(created.DocRef, created.DraftID)
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	rev, err := e.Reverse(entry.DocRef)
	if err != nil {
		t.Fatalf("reverse: %v", err)
	}
	if len(rev.Lines) != len(entry.Lines) {
		t.Fatalf("expected %d lines got %d", len(entry.Lines), len(rev.Lines))
	}
	if rev.Lines[0].Debit != entry.Lines[0].Credit || rev.Lines[0].Credit != entry.Lines[0].Debit {
		t.Fatalf("expected debit/credit swapped")
	}
}
