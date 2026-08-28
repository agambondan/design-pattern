package accounting

import (
	"context"
	"errors"
	"testing"
	"time"

	domain "github.com/agambondan/design-pattern/internal/domain/accounting"
	port "github.com/agambondan/design-pattern/internal/port/pattern_lab_service"
	pb "github.com/agambondan/design-pattern/pkg"
)

type memAccountRepo struct{ accounts map[string]domain.Account }

func (m *memAccountRepo) GetByCode(_ context.Context, tenantID, code string) (domain.Account, error) {
	if m.accounts == nil {
		return domain.Account{}, errors.New("not found")
	}
	a, ok := m.accounts[tenantID+":"+code]
	if !ok {
		return domain.Account{}, errors.New("not found")
	}
	return a, nil
}

func (m *memAccountRepo) Upsert(_ context.Context, tenantID string, account domain.Account) error {
	if m.accounts == nil {
		m.accounts = map[string]domain.Account{}
	}
	m.accounts[tenantID+":"+account.Code] = account
	return nil
}

type memJournalRepo struct {
	drafts  map[string]domain.JournalDraft
	entries map[string]domain.JournalEntry
}

func (m *memJournalRepo) SaveDraft(_ context.Context, draft domain.JournalDraft) error {
	if m.drafts == nil {
		m.drafts = map[string]domain.JournalDraft{}
	}
	m.drafts[draft.TenantID+":"+draft.DraftID] = draft
	return nil
}

func (m *memJournalRepo) GetDraft(_ context.Context, tenantID, draftID string) (domain.JournalDraft, error) {
	if m.drafts == nil {
		return domain.JournalDraft{}, errors.New("not found")
	}
	d, ok := m.drafts[tenantID+":"+draftID]
	if !ok {
		return domain.JournalDraft{}, errors.New("not found")
	}
	return d, nil
}

func (m *memJournalRepo) SaveEntry(_ context.Context, entry domain.JournalEntry) error {
	if m.entries == nil {
		m.entries = map[string]domain.JournalEntry{}
	}
	m.entries[entry.TenantID+":"+entry.DocRef] = entry
	return nil
}

func (m *memJournalRepo) GetEntryByDocRef(_ context.Context, tenantID, docRef string) (domain.JournalEntry, bool, error) {
	if m.entries == nil {
		return domain.JournalEntry{}, false, nil
	}
	e, ok := m.entries[tenantID+":"+docRef]
	return e, ok, nil
}

type memLedgerRepo struct {
	balances map[string]domain.LedgerBalance
}

func (m *memLedgerRepo) ApplyEntry(_ context.Context, entry domain.JournalEntry) error {
	if m.balances == nil {
		m.balances = map[string]domain.LedgerBalance{}
	}
	for _, l := range entry.Lines {
		key := entry.TenantID + ":" + entry.Period + ":" + l.AccountCode
		b := m.balances[key]
		b.AccountCode = l.AccountCode
		b.Period = entry.Period
		b.Debit += l.Debit
		b.Credit += l.Credit
		m.balances[key] = b
	}
	return nil
}

func (m *memLedgerRepo) TrialBalance(_ context.Context, _ string, period string) ([]domain.LedgerBalance, error) {
	out := []domain.LedgerBalance{}
	for _, v := range m.balances {
		if v.Period == period {
			out = append(out, v)
		}
	}
	return out, nil
}

func (m *memLedgerRepo) Movements(_ context.Context, tenantID, period, accountCode string) ([]domain.JournalLine, error) {
	return []domain.JournalLine{{AccountCode: accountCode, Debit: 1}}, nil
}

type lockedPeriodRepo struct{ locked bool }

func (l lockedPeriodRepo) IsLocked(context.Context, string, string) (bool, error) {
	return l.locked, nil
}
func (l lockedPeriodRepo) Lock(context.Context, string, string, string) error { return nil }

var (
	_ port.AccountRepository    = (*memAccountRepo)(nil)
	_ port.JournalRepository    = (*memJournalRepo)(nil)
	_ port.LedgerRepository     = (*memLedgerRepo)(nil)
	_ port.PeriodLockRepository = (*lockedPeriodRepo)(nil)
)

func TestOrchestratorCreateInvoice(t *testing.T) {
	o := NewOrchestrator(RepoDeps{})
	req := &pb.RunPatternRequest{
		Operation: "create_invoice",
		Invoice: &pb.InvoiceRequest{
			InvoiceId:  "INV-1",
			CustomerId: "C1",
			DocRef:     "INV-1",
			Period:     "2026-02",
			Lines:      []*pb.InvoiceLine{{Item: "Item", Amount: 100}},
		},
	}
	res, _, err := o.Execute(context.Background(), "Builder", req)
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if res.ReferenceType != "invoice" {
		t.Fatalf("expected reference_type invoice got %s", res.ReferenceType)
	}
	if res.Status == "" || res.JournalNo == "" {
		t.Fatalf("expected status/journal_no set")
	}
}

func TestOrchestratorApplyPayment(t *testing.T) {
	o := NewOrchestrator(RepoDeps{})
	req := &pb.RunPatternRequest{
		Operation: "apply_payment",
		Payment: &pb.PaymentRequest{
			PaymentId: "PAY-1",
			DocRef:    "PAY-1",
			Amount:    500,
			Allocations: []*pb.PaymentAllocation{{
				ReferenceType: "invoice",
				ReferenceId:   "INV-1",
				Amount:        500,
			}},
		},
	}
	res, _, err := o.Execute(context.Background(), "Command", req)
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if res.Status != "posted" && res.Status != "queued" {
		t.Fatalf("expected posted/queued got %s", res.Status)
	}
}

func TestOrchestratorReverseRequiresDocRef(t *testing.T) {
	o := NewOrchestrator(RepoDeps{})
	_, _, err := o.Execute(context.Background(), "State", &pb.RunPatternRequest{Operation: "reverse_entry"})
	if err == nil {
		t.Fatal("expected error for missing doc_ref")
	}
}

func TestOrchestratorPeriodLockBlocksPost(t *testing.T) {
	acct := &memAccountRepo{}
	_ = acct.Upsert(context.Background(), "t1", domain.Account{Code: "1000", IsActive: true})
	_ = acct.Upsert(context.Background(), "t1", domain.Account{Code: "4000", IsActive: true})
	o := NewOrchestrator(RepoDeps{
		AccountRepo: acct,
		JournalRepo: &memJournalRepo{},
		LedgerRepo:  &memLedgerRepo{},
		PeriodRepo:  lockedPeriodRepo{locked: true},
	})
	req := &pb.RunPatternRequest{
		Operation: "post_journal",
		Context:   &pb.AccountingContext{TenantId: "t1"},
		Draft: &pb.JournalDraft{
			DraftId: "DRAFT-1",
			DocRef:  "DOC-1",
			Period:  time.Now().UTC().Format("2006-01"),
			Lines:   []*pb.JournalLine{{AccountCode: "1000", Debit: 10}, {AccountCode: "4000", Credit: 10}},
		},
		Posting: &pb.PostingRequest{DocRef: "DOC-1", DraftId: "DRAFT-1"},
	}
	_, _, err := o.Execute(context.Background(), "Command", req)
	if err == nil {
		t.Fatal("expected period lock error")
	}
}

func TestOrchestratorLockPeriod(t *testing.T) {
	o := NewOrchestrator(RepoDeps{})
	req := &pb.RunPatternRequest{Operation: "lock_period", Period: &pb.PeriodRequest{Period: "2026-02", LockedBy: "tester"}}
	res, _, err := o.Execute(context.Background(), "Command", req)
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if res.Status != "locked" {
		t.Fatalf("expected locked got %s", res.Status)
	}
}
