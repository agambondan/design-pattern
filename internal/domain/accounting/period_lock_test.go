package accounting

import "testing"

func TestEnginePeriodLockBlocksPost(t *testing.T) {
	e := NewEngine()
	draft := JournalDraft{TenantID: "t1", DocRef: "DOC-1", Period: "2026-02", Lines: []JournalLine{{AccountCode: "1000", Debit: 100}, {AccountCode: "4000", Credit: 100}}}
	created, _, err := e.CreateDraft(draft)
	if err != nil {
		t.Fatalf("create draft: %v", err)
	}
	e.LockPeriod("2026-02")
	if _, _, _, err := e.Post(created.DocRef, created.DraftID); err == nil {
		t.Fatal("expected period locked error")
	}
}
