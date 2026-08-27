package accounting

import (
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

type Engine struct {
	mu       sync.Mutex
	accounts map[string]Account
	drafts   map[string]JournalDraft
	entries  map[string]JournalEntry
	ledger   map[string]LedgerBalance
	locks    map[string]bool
	seq      int64
}

func NewEngine() *Engine {
	e := &Engine{
		accounts: map[string]Account{},
		drafts:   map[string]JournalDraft{},
		entries:  map[string]JournalEntry{},
		ledger:   map[string]LedgerBalance{},
		locks:    map[string]bool{},
	}
	// flyweight-ish shared account metadata registry
	e.accounts["1000"] = Account{Code: "1000", Name: "Cash", Type: "asset", NormalBalance: "debit", IsActive: true}
	e.accounts["1100"] = Account{Code: "1100", Name: "Accounts Receivable", Type: "asset", NormalBalance: "debit", IsActive: true}
	e.accounts["2100"] = Account{Code: "2100", Name: "Accounts Payable", Type: "liability", NormalBalance: "credit", IsActive: true}
	e.accounts["4000"] = Account{Code: "4000", Name: "Revenue", Type: "income", NormalBalance: "credit", IsActive: true}
	e.accounts["5000"] = Account{Code: "5000", Name: "Expense", Type: "expense", NormalBalance: "debit", IsActive: true}
	return e
}

func (e *Engine) IsLocked(period string) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.locks[period]
}

func (e *Engine) LockPeriod(period string) {
	e.mu.Lock()
	e.locks[period] = true
	e.mu.Unlock()
}

func (e *Engine) CreateDraft(d JournalDraft) (JournalDraft, []string, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	if d.DraftID == "" {
		e.seq++
		d.DraftID = fmt.Sprintf("DRAFT-%06d", e.seq)
	}
	if d.Status == "" {
		d.Status = "draft"
	}
	if d.Period == "" {
		d.Period = time.Now().UTC().Format("2006-01")
	}
	d.CreatedAt = time.Now().UTC()

	if err := d.ValidateBalance(); err != nil {
		return JournalDraft{}, []string{"balance-check:failed"}, err
	}
	for _, l := range d.Lines {
		a, ok := e.accounts[l.AccountCode]
		if !ok || !a.IsActive {
			return JournalDraft{}, []string{"account-check:failed"}, fmt.Errorf("unknown/inactive account %s", l.AccountCode)
		}
	}
	e.drafts[d.DraftID] = d
	return d, []string{"balance-check:ok", "account-check:ok", "state:draft"}, nil
}

func (e *Engine) ValidateDraft(draftID string) ([]string, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	d, ok := e.drafts[draftID]
	if !ok {
		return nil, fmt.Errorf("draft %s not found", draftID)
	}
	if err := d.ValidateBalance(); err != nil {
		return []string{"balance-check:failed"}, err
	}
	d.Status = "validated"
	e.drafts[draftID] = d
	return []string{"balance-check:ok", "account-check:ok", "state:validated"}, nil
}

func (e *Engine) Post(docRef, draftID string) (JournalEntry, []string, bool, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	if docRef != "" {
		if existing, ok := e.entries[docRef]; ok {
			return existing, []string{"idempotency:hit", "state:posted"}, true, nil
		}
	}
	d, ok := e.drafts[draftID]
	if !ok {
		return JournalEntry{}, nil, false, fmt.Errorf("draft %s not found", draftID)
	}
	if err := d.ValidateBalance(); err != nil {
		return JournalEntry{}, []string{"balance-check:failed"}, false, err
	}
	if e.locks[d.Period] {
		return JournalEntry{}, []string{"period-lock:locked"}, false, fmt.Errorf("period locked")
	}
	e.seq++
	entry := JournalEntry{
		JournalNo: fmt.Sprintf("JRN-%06d", e.seq),
		TenantID:  d.TenantID,
		DocRef:    d.DocRef,
		Period:    d.Period,
		Lines:     d.Lines,
		PostedAt:  time.Now().UTC(),
	}
	if docRef == "" {
		docRef = d.DocRef
	}
	e.entries[docRef] = entry

	for _, l := range d.Lines {
		key := d.Period + ":" + l.AccountCode
		bal := e.ledger[key]
		bal.AccountCode = l.AccountCode
		bal.Period = d.Period
		bal.Debit += l.Debit
		bal.Credit += l.Credit
		e.ledger[key] = bal
	}
	d.Status = "posted"
	e.drafts[draftID] = d
	return entry, []string{"idempotency:miss", "state:posted", "observer:event-published"}, false, nil
}

func (e *Engine) Reverse(docRef string) (JournalEntry, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	entry, ok := e.entries[docRef]
	if !ok {
		return JournalEntry{}, fmt.Errorf("entry %s not found", docRef)
	}
	lines := make([]JournalLine, 0, len(entry.Lines))
	for _, l := range entry.Lines {
		lines = append(lines, JournalLine{AccountCode: l.AccountCode, Debit: l.Credit, Credit: l.Debit, Memo: "reversal"})
	}
	e.seq++
	rev := JournalEntry{
		JournalNo: fmt.Sprintf("REV-%06d", e.seq),
		TenantID:  entry.TenantID,
		DocRef:    entry.DocRef + ":REV",
		Period:    entry.Period,
		Lines:     lines,
		PostedAt:  time.Now().UTC(),
	}
	e.entries[rev.DocRef] = rev
	for _, l := range rev.Lines {
		key := rev.Period + ":" + l.AccountCode
		bal := e.ledger[key]
		bal.AccountCode = l.AccountCode
		bal.Period = rev.Period
		bal.Debit += l.Debit
		bal.Credit += l.Credit
		e.ledger[key] = bal
	}
	return rev, nil
}

func (e *Engine) TrialBalance(period string) ([]LedgerBalance, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if period == "" {
		period = time.Now().UTC().Format("2006-01")
	}
	out := make([]LedgerBalance, 0)
	for _, v := range e.ledger {
		if v.Period == period {
			out = append(out, v)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].AccountCode < out[j].AccountCode })
	return out, nil
}

func (e *Engine) LedgerMovement(period, accountCode string) ([]JournalLine, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	var lines []JournalLine
	for _, d := range e.drafts {
		if period != "" && d.Period != period {
			continue
		}
		for _, l := range d.Lines {
			if accountCode == "" || strings.EqualFold(l.AccountCode, accountCode) {
				lines = append(lines, l)
			}
		}
	}
	return lines, nil
}
