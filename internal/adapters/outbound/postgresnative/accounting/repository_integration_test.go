package accounting

import (
	"context"
	"os"
	"testing"
	"time"

	postgresnative "github.com/agambondan/design-pattern/internal/adapters/outbound/postgresnative"
	acc "github.com/agambondan/design-pattern/internal/domain/accounting"
	ap "github.com/agambondan/design-pattern/internal/domain/ap"
	ar "github.com/agambondan/design-pattern/internal/domain/ar"
	pay "github.com/agambondan/design-pattern/internal/domain/payment"
)

func TestRepository_NativeAccountingFlow(t *testing.T) {
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("set TEST_POSTGRES_DSN to run postgres-native accounting integration test")
	}
	store, err := postgresnative.New(dsn)
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	defer store.Close()

	repo := New(store.DB())
	ctx := context.Background()
	if err := repo.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	_ = repo.Upsert(ctx, "t1", acc.Account{Code: "1000", IsActive: true})
	_ = repo.Upsert(ctx, "t1", acc.Account{Code: "4000", IsActive: true})

	draft := acc.JournalDraft{DraftID: "D1", TenantID: "t1", DocRef: "DOC-1", Period: "2026-02", Lines: []acc.JournalLine{{AccountCode: "1000", Debit: 10}, {AccountCode: "4000", Credit: 10}}}
	if err := repo.SaveDraft(ctx, draft); err != nil {
		t.Fatalf("save draft: %v", err)
	}
	if _, err := repo.GetDraft(ctx, "t1", "D1"); err != nil {
		t.Fatalf("get draft: %v", err)
	}

	entry := acc.JournalEntry{JournalNo: "J1", TenantID: "t1", DocRef: "DOC-1", Period: "2026-02", Lines: draft.Lines, PostedAt: time.Now().UTC()}
	if err := repo.SaveEntry(ctx, entry); err != nil {
		t.Fatalf("save entry: %v", err)
	}
	if err := repo.ApplyEntry(ctx, entry); err != nil {
		t.Fatalf("apply entry: %v", err)
	}
	rows, err := repo.TrialBalance(ctx, "t1", "2026-02")
	if err != nil || len(rows) == 0 {
		t.Fatalf("trial balance: %v", err)
	}

	inv := ar.Invoice{InvoiceID: "INV-1", TenantID: "t1", CustomerID: "C1", DocRef: "INV-1", Period: "2026-02", Amount: 100, Status: ar.InvoiceDraft, CreatedAt: time.Now().UTC()}
	if err := repo.SaveInvoice(ctx, inv); err != nil {
		t.Fatalf("save invoice: %v", err)
	}
	bill := ap.Bill{BillID: "B1", TenantID: "t1", VendorID: "V1", DocRef: "B1", Period: "2026-02", Amount: 50, Status: ap.BillDraft, CreatedAt: time.Now().UTC()}
	if err := repo.SaveBill(ctx, bill); err != nil {
		t.Fatalf("save bill: %v", err)
	}
	payment := pay.Payment{PaymentID: "P1", TenantID: "t1", DocRef: "P1", Amount: 50, CreatedAt: time.Now().UTC()}
	if err := repo.SavePayment(ctx, payment); err != nil {
		t.Fatalf("save payment: %v", err)
	}

	if err := repo.Lock(ctx, "t1", "2026-02", "tester"); err != nil {
		t.Fatalf("lock period: %v", err)
	}
	if locked, err := repo.IsLocked(ctx, "t1", "2026-02"); err != nil || !locked {
		t.Fatalf("expected locked period")
	}
}
