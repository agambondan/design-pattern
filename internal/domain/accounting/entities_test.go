package accounting

import "testing"

func TestJournalDraftValidateBalance(t *testing.T) {
	d := JournalDraft{Lines: []JournalLine{{AccountCode: "1000", Debit: 100}, {AccountCode: "4000", Credit: 100}}}
	if err := d.ValidateBalance(); err != nil {
		t.Fatalf("expected valid draft: %v", err)
	}

	bad := JournalDraft{Lines: []JournalLine{{AccountCode: "1000", Debit: 100}, {AccountCode: "4000", Credit: 90}}}
	if err := bad.ValidateBalance(); err == nil {
		t.Fatal("expected unbalanced draft error")
	}
}
