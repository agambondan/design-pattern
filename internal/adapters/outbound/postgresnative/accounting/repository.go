package accounting

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	acc "github.com/agambondan/design-pattern/internal/domain/accounting"
)

type Repository struct {
	db *sql.DB
}

func New(db *sql.DB) *Repository { return &Repository{db: db} }

func (r *Repository) Migrate(ctx context.Context) error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS accounts (tenant_id TEXT NOT NULL, code TEXT NOT NULL, name TEXT NOT NULL, type TEXT NOT NULL, normal_balance TEXT NOT NULL, is_active BOOLEAN NOT NULL, PRIMARY KEY(tenant_id, code))`,
		`CREATE TABLE IF NOT EXISTS journal_drafts (tenant_id TEXT NOT NULL, draft_id TEXT NOT NULL, doc_ref TEXT NOT NULL, journal_type TEXT NOT NULL, period TEXT NOT NULL, status TEXT NOT NULL, lines_json JSONB NOT NULL, PRIMARY KEY(tenant_id, draft_id))`,
		`CREATE TABLE IF NOT EXISTS journal_entries (tenant_id TEXT NOT NULL, doc_ref TEXT NOT NULL, journal_no TEXT NOT NULL, period TEXT NOT NULL, posted_at TIMESTAMPTZ NOT NULL, lines_json JSONB NOT NULL, PRIMARY KEY(tenant_id, doc_ref))`,
		`CREATE TABLE IF NOT EXISTS ledger_balances (tenant_id TEXT NOT NULL, period TEXT NOT NULL, account_code TEXT NOT NULL, debit DOUBLE PRECISION NOT NULL, credit DOUBLE PRECISION NOT NULL, PRIMARY KEY(tenant_id, period, account_code))`,
		`CREATE TABLE IF NOT EXISTS period_locks (tenant_id TEXT NOT NULL, period TEXT NOT NULL, locked_by TEXT NOT NULL, locked_at TIMESTAMPTZ NOT NULL, PRIMARY KEY(tenant_id, period))`,
		`CREATE TABLE IF NOT EXISTS invoices (tenant_id TEXT NOT NULL, invoice_id TEXT NOT NULL, customer_id TEXT NOT NULL, doc_ref TEXT NOT NULL, period TEXT NOT NULL, amount DOUBLE PRECISION NOT NULL, status TEXT NOT NULL, lines_json JSONB NOT NULL, created_at TIMESTAMPTZ NOT NULL, PRIMARY KEY(tenant_id, invoice_id))`,
		`CREATE TABLE IF NOT EXISTS bills (tenant_id TEXT NOT NULL, bill_id TEXT NOT NULL, vendor_id TEXT NOT NULL, doc_ref TEXT NOT NULL, period TEXT NOT NULL, amount DOUBLE PRECISION NOT NULL, status TEXT NOT NULL, lines_json JSONB NOT NULL, created_at TIMESTAMPTZ NOT NULL, PRIMARY KEY(tenant_id, bill_id))`,
		`CREATE TABLE IF NOT EXISTS payments (tenant_id TEXT NOT NULL, payment_id TEXT NOT NULL, doc_ref TEXT NOT NULL, amount DOUBLE PRECISION NOT NULL, allocations_json JSONB NOT NULL, created_at TIMESTAMPTZ NOT NULL, PRIMARY KEY(tenant_id, payment_id))`,
	}
	for _, q := range queries {
		if _, err := r.db.ExecContext(ctx, q); err != nil {
			return err
		}
	}
	return nil
}

func (r *Repository) GetByCode(ctx context.Context, tenantID, code string) (acc.Account, error) {
	row := r.db.QueryRowContext(ctx, `SELECT code,name,type,normal_balance,is_active FROM accounts WHERE tenant_id=$1 AND code=$2`, tenantID, code)
	var a acc.Account
	if err := row.Scan(&a.Code, &a.Name, &a.Type, &a.NormalBalance, &a.IsActive); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return acc.Account{}, fmt.Errorf("account %s not found", code)
		}
		return acc.Account{}, err
	}
	return a, nil
}

func (r *Repository) Upsert(ctx context.Context, tenantID string, account acc.Account) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO accounts(tenant_id,code,name,type,normal_balance,is_active)
VALUES($1,$2,$3,$4,$5,$6)
ON CONFLICT(tenant_id,code) DO UPDATE SET name=EXCLUDED.name,type=EXCLUDED.type,normal_balance=EXCLUDED.normal_balance,is_active=EXCLUDED.is_active`,
		tenantID, account.Code, account.Name, account.Type, account.NormalBalance, account.IsActive)
	return err
}

func (r *Repository) SaveDraft(ctx context.Context, d acc.JournalDraft) error {
	lines, _ := json.Marshal(d.Lines)
	_, err := r.db.ExecContext(ctx, `INSERT INTO journal_drafts(tenant_id,draft_id,doc_ref,journal_type,period,status,lines_json)
VALUES($1,$2,$3,$4,$5,$6,$7)
ON CONFLICT(tenant_id,draft_id) DO UPDATE SET doc_ref=EXCLUDED.doc_ref,journal_type=EXCLUDED.journal_type,period=EXCLUDED.period,status=EXCLUDED.status,lines_json=EXCLUDED.lines_json`,
		d.TenantID, d.DraftID, d.DocRef, d.JournalType, d.Period, d.Status, lines)
	return err
}

func (r *Repository) GetDraft(ctx context.Context, tenantID, draftID string) (acc.JournalDraft, error) {
	row := r.db.QueryRowContext(ctx, `SELECT draft_id,doc_ref,journal_type,period,status,lines_json FROM journal_drafts WHERE tenant_id=$1 AND draft_id=$2`, tenantID, draftID)
	var d acc.JournalDraft
	var linesRaw []byte
	if err := row.Scan(&d.DraftID, &d.DocRef, &d.JournalType, &d.Period, &d.Status, &linesRaw); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return acc.JournalDraft{}, fmt.Errorf("draft %s not found", draftID)
		}
		return acc.JournalDraft{}, err
	}
	d.TenantID = tenantID
	_ = json.Unmarshal(linesRaw, &d.Lines)
	return d, nil
}

func (r *Repository) SaveEntry(ctx context.Context, e acc.JournalEntry) error {
	lines, _ := json.Marshal(e.Lines)
	_, err := r.db.ExecContext(ctx, `INSERT INTO journal_entries(tenant_id,doc_ref,journal_no,period,posted_at,lines_json)
VALUES($1,$2,$3,$4,$5,$6)
ON CONFLICT(tenant_id,doc_ref) DO NOTHING`, e.TenantID, e.DocRef, e.JournalNo, e.Period, e.PostedAt, lines)
	return err
}

func (r *Repository) GetEntryByDocRef(ctx context.Context, tenantID, docRef string) (acc.JournalEntry, bool, error) {
	row := r.db.QueryRowContext(ctx, `SELECT journal_no,period,posted_at,lines_json FROM journal_entries WHERE tenant_id=$1 AND doc_ref=$2`, tenantID, docRef)
	var e acc.JournalEntry
	var linesRaw []byte
	if err := row.Scan(&e.JournalNo, &e.Period, &e.PostedAt, &linesRaw); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return acc.JournalEntry{}, false, nil
		}
		return acc.JournalEntry{}, false, err
	}
	e.TenantID = tenantID
	e.DocRef = docRef
	_ = json.Unmarshal(linesRaw, &e.Lines)
	return e, true, nil
}

func (r *Repository) ApplyEntry(ctx context.Context, e acc.JournalEntry) error {
	for _, l := range e.Lines {
		_, err := r.db.ExecContext(ctx, `INSERT INTO ledger_balances(tenant_id,period,account_code,debit,credit)
VALUES($1,$2,$3,$4,$5)
ON CONFLICT(tenant_id,period,account_code) DO UPDATE SET debit=ledger_balances.debit+EXCLUDED.debit, credit=ledger_balances.credit+EXCLUDED.credit`,
			e.TenantID, e.Period, l.AccountCode, l.Debit, l.Credit)
		if err != nil {
			return fmt.Errorf("apply ledger %s: %w", l.AccountCode, err)
		}
	}
	return nil
}

func (r *Repository) TrialBalance(ctx context.Context, tenantID, period string) ([]acc.LedgerBalance, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT account_code,period,debit,credit FROM ledger_balances WHERE tenant_id=$1 AND period=$2 ORDER BY account_code`, tenantID, period)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []acc.LedgerBalance{}
	for rows.Next() {
		var b acc.LedgerBalance
		if err := rows.Scan(&b.AccountCode, &b.Period, &b.Debit, &b.Credit); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

func (r *Repository) Movements(ctx context.Context, tenantID, period, accountCode string) ([]acc.JournalLine, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT lines_json FROM journal_entries WHERE tenant_id=$1 AND period=$2`, tenantID, period)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	lines := []acc.JournalLine{}
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		var entryLines []acc.JournalLine
		if err := json.Unmarshal(raw, &entryLines); err != nil {
			return nil, err
		}
		for _, l := range entryLines {
			if accountCode == "" || l.AccountCode == accountCode {
				lines = append(lines, l)
			}
		}
	}
	return lines, rows.Err()
}
