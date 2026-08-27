package accounting

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	domain "github.com/agambondan/design-pattern/internal/domain/accounting"
	ap "github.com/agambondan/design-pattern/internal/domain/ap"
	ar "github.com/agambondan/design-pattern/internal/domain/ar"
	payment "github.com/agambondan/design-pattern/internal/domain/payment"
	port "github.com/agambondan/design-pattern/internal/port/pattern_lab_service"
	pb "github.com/agambondan/design-pattern/pkg"
)

const (
	accountCash    = "1000"
	accountAR      = "1100"
	accountAP      = "2100"
	accountRevenue = "4000"
	accountExpense = "5000"
)

var allowedOperations = map[string]struct{}{
	"create_draft":   {},
	"validate_draft": {},
	"post_journal":   {},
	"trial_balance":  {},
	"ledger_query":   {},
	"create_invoice": {},
	"create_bill":    {},
	"apply_payment":  {},
	"reverse_entry":  {},
	"lock_period":    {},
	"close_period":   {},
}

type RepoDeps struct {
	AccountRepo port.AccountRepository
	JournalRepo port.JournalRepository
	LedgerRepo  port.LedgerRepository
	PeriodRepo  port.PeriodLockRepository
	InvoiceRepo port.InvoiceRepository
	BillRepo    port.BillRepository
	PaymentRepo port.PaymentRepository
	Queue       port.Queue
	EventBus    port.EventBusPort
	Exchange    port.ExchangeRatePort
}

type Orchestrator struct {
	engine *domain.Engine
	repos  RepoDeps
}

func NewOrchestrator(deps RepoDeps) *Orchestrator {
	o := &Orchestrator{repos: deps}
	if deps.AccountRepo == nil || deps.JournalRepo == nil || deps.LedgerRepo == nil {
		o.engine = domain.NewEngine()
		return o
	}
	_ = deps.AccountRepo.Upsert(context.Background(), "default-tenant", domain.Account{Code: accountCash, Name: "Cash", Type: "asset", NormalBalance: "debit", IsActive: true})
	_ = deps.AccountRepo.Upsert(context.Background(), "default-tenant", domain.Account{Code: accountAR, Name: "Accounts Receivable", Type: "asset", NormalBalance: "debit", IsActive: true})
	_ = deps.AccountRepo.Upsert(context.Background(), "default-tenant", domain.Account{Code: accountAP, Name: "Accounts Payable", Type: "liability", NormalBalance: "credit", IsActive: true})
	_ = deps.AccountRepo.Upsert(context.Background(), "default-tenant", domain.Account{Code: accountRevenue, Name: "Revenue", Type: "income", NormalBalance: "credit", IsActive: true})
	_ = deps.AccountRepo.Upsert(context.Background(), "default-tenant", domain.Account{Code: accountExpense, Name: "Expense", Type: "expense", NormalBalance: "debit", IsActive: true})
	return o
}

func (o *Orchestrator) useDB() bool {
	return o.engine == nil && o.repos.AccountRepo != nil && o.repos.JournalRepo != nil && o.repos.LedgerRepo != nil
}

func (o *Orchestrator) Execute(ctx context.Context, patternName string, req *pb.RunPatternRequest) (*pb.AccountingResult, *pb.PatternExecutionMeta, error) {
	if req == nil {
		req = &pb.RunPatternRequest{}
	}
	if ctx == nil {
		ctx = context.Background()
	}
	op := strings.ToLower(strings.TrimSpace(req.GetOperation()))
	if op == "" {
		op = defaultOperationForPattern(patternName)
	}
	if _, ok := allowedOperations[op]; !ok {
		return nil, &pb.PatternExecutionMeta{ExecutionStage: op}, fmt.Errorf("unsupported operation: %s", op)
	}
	actx := req.GetContext()
	if actx == nil {
		actx = &pb.AccountingContext{TenantId: "default-tenant", Currency: "IDR"}
	}
	if actx.TenantId == "" {
		actx.TenantId = "default-tenant"
	}

	res := &pb.AccountingResult{Status: "ok"}
	meta := &pb.PatternExecutionMeta{ExecutionStage: op}
	meta.PatternsUsed = append(meta.PatternsUsed, basePatternsForOperation(op)...)
	meta.PatternsUsed = append(meta.PatternsUsed, patternName)

	if o.useDB() {
		return o.executeDB(ctx, actx.TenantId, actx.Currency, op, req, res, meta)
	}
	return o.executeMemory(ctx, actx.TenantId, actx.Currency, op, req, res, meta)
}

func (o *Orchestrator) executeMemory(ctx context.Context, tenantID, currency, op string, req *pb.RunPatternRequest, res *pb.AccountingResult, meta *pb.PatternExecutionMeta) (*pb.AccountingResult, *pb.PatternExecutionMeta, error) {
	switch op {
	case "create_draft":
		draft := toDomainDraft(tenantID, req.GetDraft())
		created, validations, err := o.engine.CreateDraft(draft)
		if err != nil {
			return nil, meta, err
		}
		res.JournalNo = created.DraftID
		res.Status = created.Status
		res.Debits, res.Credits = sumDraft(created)
		res.Validations = validations
		res.Messages = []string{"draft created"}
		meta.DecisionTrace = []string{"builder:draft", "chain:validate", "state:draft"}
	case "validate_draft":
		id := req.GetDraft().GetDraftId()
		if id == "" {
			id = req.GetPosting().GetDraftId()
		}
		validations, err := o.engine.ValidateDraft(id)
		if err != nil {
			draft := toDomainDraft(tenantID, req.GetDraft())
			_, _, cErr := o.engine.CreateDraft(draft)
			if cErr != nil {
				return nil, meta, err
			}
			validations, err = o.engine.ValidateDraft(draft.DraftID)
			if err != nil {
				return nil, meta, err
			}
			id = draft.DraftID
		}
		res.Status = "validated"
		res.JournalNo = id
		res.Validations = validations
		res.Messages = []string{"draft validated"}
		meta.DecisionTrace = []string{"chain:validate", "state:validated", "mediator:coordinated"}
	case "post_journal":
		if req.GetPosting().GetDeferred() && o.repos.Queue != nil {
			payload, _ := json.Marshal(req)
			_ = o.repos.Queue.Enqueue(ctx, "post_journal", payload)
			res.Status = "queued"
			res.Messages = []string{"posting deferred to worker"}
			meta.DecisionTrace = []string{"command:enqueue", "template:worker"}
			return res, meta, nil
		}
		if req.GetDraft() != nil && o.engine.IsLocked(req.GetDraft().GetPeriod()) {
			return nil, meta, errors.New("period locked")
		}
		entry, validations, idempotent, err := o.engine.Post(req.GetPosting().GetDocRef(), req.GetPosting().GetDraftId())
		if err != nil {
			draft := toDomainDraft(tenantID, req.GetDraft())
			if _, _, cErr := o.engine.CreateDraft(draft); cErr != nil {
				return nil, meta, err
			}
			entry, validations, idempotent, err = o.engine.Post(req.GetPosting().GetDocRef(), draft.DraftID)
			if err != nil {
				return nil, meta, err
			}
		}
		res.JournalNo = entry.JournalNo
		res.Status = "posted"
		res.PostedAt = entry.PostedAt.Format(time.RFC3339)
		res.Debits, res.Credits = sumEntry(entry)
		res.Validations = validations
		if idempotent {
			res.Messages = []string{"idempotent replay"}
		} else {
			res.Messages = []string{"journal posted"}
		}
		meta.DecisionTrace = []string{"command:execute", "observer:publish", "state:posted"}
	case "trial_balance":
		rows, err := o.engine.TrialBalance(req.GetTrialBalance().GetPeriod())
		if err != nil {
			return nil, meta, err
		}
		var totalDebit, totalCredit float64
		for _, r := range rows {
			totalDebit += r.Debit
			totalCredit += r.Credit
		}
		res.Status = "reported"
		res.Debits = totalDebit
		res.Credits = totalCredit
		res.Messages = []string{fmt.Sprintf("trial-balance rows: %d", len(rows))}
		meta.DecisionTrace = []string{"visitor:trial-balance", "iterator:rows"}
	case "ledger_query":
		lines, err := o.engine.LedgerMovement(req.GetLedgerQuery().GetPeriod(), req.GetLedgerQuery().GetAccountCode())
		if err != nil {
			return nil, meta, err
		}
		var totalDebit, totalCredit float64
		for _, l := range lines {
			totalDebit += l.Debit
			totalCredit += l.Credit
		}
		res.Status = "reported"
		res.Debits = totalDebit
		res.Credits = totalCredit
		res.Messages = []string{fmt.Sprintf("ledger movement lines: %d", len(lines))}
		meta.DecisionTrace = []string{"iterator:movements", "proxy:guarded-read"}
	case "create_invoice":
		inv, draft, err := o.buildInvoice(ctx, tenantID, currency, req)
		if err != nil {
			return nil, meta, err
		}
		res.ReferenceType = "invoice"
		res.ReferenceId = inv.InvoiceID
		return o.executeMemory(ctx, tenantID, currency, "create_draft", withDraft(req, draft), res, meta)
	case "create_bill":
		bill, draft, err := o.buildBill(ctx, tenantID, currency, req)
		if err != nil {
			return nil, meta, err
		}
		res.ReferenceType = "bill"
		res.ReferenceId = bill.BillID
		return o.executeMemory(ctx, tenantID, currency, "create_draft", withDraft(req, draft), res, meta)
	case "apply_payment":
		pay, draft, err := o.buildPayment(ctx, tenantID, currency, req)
		if err != nil {
			return nil, meta, err
		}
		res.ReferenceType = "payment"
		res.ReferenceId = pay.PaymentID
		return o.executeMemory(ctx, tenantID, currency, "post_journal", withDraft(req, draft), res, meta)
	case "reverse_entry":
		docRef := req.GetPosting().GetDocRef()
		if docRef == "" {
			return nil, meta, errors.New("doc_ref required for reverse")
		}
		entry, err := o.engine.Reverse(docRef)
		if err != nil {
			return nil, meta, err
		}
		res.JournalNo = entry.JournalNo
		res.Status = "reversed"
		res.ReversedOf = docRef
		res.Debits, res.Credits = sumEntry(entry)
		res.Messages = []string{"journal reversed"}
		meta.DecisionTrace = []string{"state:reversed", "memento:snapshot", "observer:publish"}
	case "lock_period", "close_period":
		period := req.GetPeriod().GetPeriod()
		if period == "" {
			return nil, meta, errors.New("period is required")
		}
		o.engine.LockPeriod(period)
		res.Status = "locked"
		res.Messages = []string{"period locked"}
		meta.DecisionTrace = []string{"state:locked", "command:execute"}
	default:
		return nil, meta, fmt.Errorf("unsupported operation: %s", op)
	}
	return res, meta, nil
}

func (o *Orchestrator) executeDB(ctx context.Context, tenantID, currency, op string, req *pb.RunPatternRequest, res *pb.AccountingResult, meta *pb.PatternExecutionMeta) (*pb.AccountingResult, *pb.PatternExecutionMeta, error) {
	switch op {
	case "create_draft":
		draft := toDomainDraft(tenantID, req.GetDraft())
		if err := draft.ValidateBalance(); err != nil {
			return nil, meta, err
		}
		if err := ensureAccountsActive(ctx, o.repos.AccountRepo, tenantID, draft.Lines); err != nil {
			return nil, meta, err
		}
		draft.Status = "draft"
		if err := o.repos.JournalRepo.SaveDraft(ctx, draft); err != nil {
			return nil, meta, err
		}
		res.JournalNo = draft.DraftID
		res.Status = draft.Status
		res.Debits, res.Credits = sumDraft(draft)
		res.Validations = []string{"balance-check:ok", "account-check:ok", "state:draft"}
		res.Messages = []string{"draft created"}
		meta.DecisionTrace = []string{"builder:draft", "chain:validate", "state:draft", "bridge:repo"}
	case "validate_draft":
		draftID := req.GetDraft().GetDraftId()
		if draftID == "" {
			draftID = req.GetPosting().GetDraftId()
		}
		d, err := o.repos.JournalRepo.GetDraft(ctx, tenantID, draftID)
		if err != nil {
			draft := toDomainDraft(tenantID, req.GetDraft())
			if err := draft.ValidateBalance(); err != nil {
				return nil, meta, err
			}
			if err := ensureAccountsActive(ctx, o.repos.AccountRepo, tenantID, draft.Lines); err != nil {
				return nil, meta, err
			}
			draft.Status = "draft"
			if err := o.repos.JournalRepo.SaveDraft(ctx, draft); err != nil {
				return nil, meta, err
			}
			d = draft
		}
		if err := d.ValidateBalance(); err != nil {
			return nil, meta, err
		}
		d.Status = "validated"
		if err := o.repos.JournalRepo.SaveDraft(ctx, d); err != nil {
			return nil, meta, err
		}
		res.JournalNo = draftID
		res.Status = "validated"
		res.Debits, res.Credits = sumDraft(d)
		res.Validations = []string{"balance-check:ok", "account-check:ok", "state:validated"}
		res.Messages = []string{"draft validated"}
		meta.DecisionTrace = []string{"chain:validate", "mediator:coordinated", "state:validated", "bridge:repo"}
	case "post_journal":
		if req.GetPosting().GetDeferred() && o.repos.Queue != nil {
			payload, _ := json.Marshal(req)
			_ = o.repos.Queue.Enqueue(ctx, "post_journal", payload)
			res.Status = "queued"
			res.Messages = []string{"posting deferred to worker"}
			meta.DecisionTrace = []string{"command:enqueue", "template:worker"}
			return res, meta, nil
		}
		docRef := req.GetPosting().GetDocRef()
		draftID := req.GetPosting().GetDraftId()
		if entry, found, err := o.repos.JournalRepo.GetEntryByDocRef(ctx, tenantID, docRef); err == nil && found {
			res.JournalNo = entry.JournalNo
			res.Status = "posted"
			res.PostedAt = entry.PostedAt.Format(time.RFC3339)
			res.Debits, res.Credits = sumEntry(entry)
			res.Validations = []string{"idempotency:hit", "state:posted"}
			res.Messages = []string{"idempotent replay"}
			meta.DecisionTrace = []string{"command:execute", "idempotency:hit", "state:posted"}
			return res, meta, nil
		}
		d, err := o.repos.JournalRepo.GetDraft(ctx, tenantID, draftID)
		if err != nil {
			draft := toDomainDraft(tenantID, req.GetDraft())
			if err := draft.ValidateBalance(); err != nil {
				return nil, meta, err
			}
			if err := ensureAccountsActive(ctx, o.repos.AccountRepo, tenantID, draft.Lines); err != nil {
				return nil, meta, err
			}
			draft.Status = "draft"
			if err := o.repos.JournalRepo.SaveDraft(ctx, draft); err != nil {
				return nil, meta, err
			}
			d = draft
		}
		if err := d.ValidateBalance(); err != nil {
			return nil, meta, err
		}
		if o.repos.PeriodRepo != nil {
			locked, err := o.repos.PeriodRepo.IsLocked(ctx, tenantID, d.Period)
			if err != nil {
				return nil, meta, err
			}
			if locked {
				return nil, meta, errors.New("period locked")
			}
		}
		jNo := fmt.Sprintf("JRN-%d", time.Now().UTC().UnixNano())
		entry := domain.JournalEntry{JournalNo: jNo, TenantID: tenantID, DocRef: docRef, Period: d.Period, Lines: d.Lines, PostedAt: time.Now().UTC()}
		if err := o.repos.JournalRepo.SaveEntry(ctx, entry); err != nil {
			return nil, meta, err
		}
		if err := o.repos.LedgerRepo.ApplyEntry(ctx, entry); err != nil {
			return nil, meta, err
		}
		d.Status = "posted"
		_ = o.repos.JournalRepo.SaveDraft(ctx, d)
		if o.repos.EventBus != nil {
			_ = o.repos.EventBus.Publish(ctx, "journal.posted", map[string]any{"journal_no": entry.JournalNo, "doc_ref": entry.DocRef})
		}
		res.JournalNo = entry.JournalNo
		res.Status = "posted"
		res.PostedAt = entry.PostedAt.Format(time.RFC3339)
		res.Debits, res.Credits = sumEntry(entry)
		res.Validations = []string{"idempotency:miss", "state:posted", "observer:event-published"}
		res.Messages = []string{"journal posted"}
		meta.DecisionTrace = []string{"command:execute", "observer:publish", "state:posted", "bridge:repo"}
	case "trial_balance":
		rows, err := o.repos.LedgerRepo.TrialBalance(ctx, tenantID, req.GetTrialBalance().GetPeriod())
		if err != nil {
			return nil, meta, err
		}
		var debit, credit float64
		for _, r := range rows {
			debit += r.Debit
			credit += r.Credit
		}
		res.Status = "reported"
		res.Debits = debit
		res.Credits = credit
		res.Messages = []string{fmt.Sprintf("trial-balance rows: %d", len(rows))}
		meta.DecisionTrace = []string{"visitor:trial-balance", "iterator:rows", "bridge:repo"}
	case "ledger_query":
		lines, err := o.repos.LedgerRepo.Movements(ctx, tenantID, req.GetLedgerQuery().GetPeriod(), req.GetLedgerQuery().GetAccountCode())
		if err != nil {
			return nil, meta, err
		}
		var debit, credit float64
		for _, l := range lines {
			debit += l.Debit
			credit += l.Credit
		}
		res.Status = "reported"
		res.Debits = debit
		res.Credits = credit
		res.Messages = []string{fmt.Sprintf("ledger movement lines: %d", len(lines))}
		meta.DecisionTrace = []string{"iterator:movements", "proxy:guarded-read", "bridge:repo"}
	case "create_invoice":
		inv, draft, err := o.buildInvoice(ctx, tenantID, currency, req)
		if err != nil {
			return nil, meta, err
		}
		if o.repos.InvoiceRepo != nil {
			_ = o.repos.InvoiceRepo.SaveInvoice(ctx, inv)
		}
		res.ReferenceType = "invoice"
		res.ReferenceId = inv.InvoiceID
		return o.executeDB(ctx, tenantID, currency, "create_draft", withDraft(req, draft), res, meta)
	case "create_bill":
		bill, draft, err := o.buildBill(ctx, tenantID, currency, req)
		if err != nil {
			return nil, meta, err
		}
		if o.repos.BillRepo != nil {
			_ = o.repos.BillRepo.SaveBill(ctx, bill)
		}
		res.ReferenceType = "bill"
		res.ReferenceId = bill.BillID
		return o.executeDB(ctx, tenantID, currency, "create_draft", withDraft(req, draft), res, meta)
	case "apply_payment":
		pay, draft, err := o.buildPayment(ctx, tenantID, currency, req)
		if err != nil {
			return nil, meta, err
		}
		if o.repos.PaymentRepo != nil {
			_ = o.repos.PaymentRepo.SavePayment(ctx, pay)
		}
		res.ReferenceType = "payment"
		res.ReferenceId = pay.PaymentID
		out, metaOut, err := o.executeDB(ctx, tenantID, currency, "post_journal", withDraft(req, draft), res, meta)
		if err != nil {
			return nil, metaOut, err
		}
		allocInv := map[string]float64{}
		allocBill := map[string]float64{}
		for _, a := range req.GetPayment().GetAllocations() {
			switch strings.ToLower(a.GetReferenceType()) {
			case "invoice":
				allocInv[a.GetReferenceId()] += a.GetAmount()
			case "bill":
				allocBill[a.GetReferenceId()] += a.GetAmount()
			}
		}
		if o.repos.InvoiceRepo != nil {
			for id, amt := range allocInv {
				if inv, err := o.repos.InvoiceRepo.GetInvoiceByID(ctx, tenantID, id); err == nil {
					if amt >= inv.Amount {
						inv.Status = ar.InvoicePaid
					} else {
						inv.Status = ar.InvoicePosted
					}
					_ = o.repos.InvoiceRepo.SaveInvoice(ctx, inv)
				}
			}
		}
		if o.repos.BillRepo != nil {
			for id, amt := range allocBill {
				if bill, err := o.repos.BillRepo.GetBillByID(ctx, tenantID, id); err == nil {
					if amt >= bill.Amount {
						bill.Status = ap.BillPaid
					} else {
						bill.Status = ap.BillPosted
					}
					_ = o.repos.BillRepo.SaveBill(ctx, bill)
				}
			}
		}
		return out, metaOut, nil
	case "reverse_entry":
		docRef := req.GetPosting().GetDocRef()
		entry, found, err := o.repos.JournalRepo.GetEntryByDocRef(ctx, tenantID, docRef)
		if err != nil {
			return nil, meta, err
		}
		if !found {
			return nil, meta, errors.New("entry not found")
		}
		if o.repos.PeriodRepo != nil {
			locked, err := o.repos.PeriodRepo.IsLocked(ctx, tenantID, entry.Period)
			if err != nil {
				return nil, meta, err
			}
			if locked {
				return nil, meta, errors.New("period locked")
			}
		}
		rev := reverseEntry(entry)
		rev.DocRef = docRef + ":REV"
		if err := o.repos.JournalRepo.SaveEntry(ctx, rev); err != nil {
			return nil, meta, err
		}
		if err := o.repos.LedgerRepo.ApplyEntry(ctx, rev); err != nil {
			return nil, meta, err
		}
		if o.repos.EventBus != nil {
			_ = o.repos.EventBus.Publish(ctx, "journal.reversed", map[string]any{"journal_no": rev.JournalNo, "doc_ref": docRef})
		}
		res.JournalNo = rev.JournalNo
		res.Status = "reversed"
		res.ReversedOf = entry.JournalNo
		res.Debits, res.Credits = sumEntry(rev)
		res.Messages = []string{"journal reversed"}
		meta.DecisionTrace = []string{"state:reversed", "memento:snapshot", "observer:publish"}
		return res, meta, nil
	case "lock_period", "close_period":
		period := req.GetPeriod().GetPeriod()
		if period == "" {
			return nil, meta, errors.New("period is required")
		}
		lockedBy := req.GetPeriod().GetLockedBy()
		if lockedBy == "" {
			lockedBy = "system"
		}
		if o.repos.PeriodRepo != nil {
			if err := o.repos.PeriodRepo.Lock(ctx, tenantID, period, lockedBy); err != nil {
				return nil, meta, err
			}
		}
		res.Status = "locked"
		res.Messages = []string{"period locked"}
		meta.DecisionTrace = []string{"state:locked", "command:execute"}
		return res, meta, nil
	default:
		return nil, meta, fmt.Errorf("unsupported operation: %s", op)
	}
	return res, meta, nil
}

func ensureAccountsActive(ctx context.Context, repo port.AccountRepository, tenantID string, lines []domain.JournalLine) error {
	for _, line := range lines {
		account, err := repo.GetByCode(ctx, tenantID, line.AccountCode)
		if err != nil {
			return err
		}
		if !account.IsActive {
			return errors.New("inactive account: " + line.AccountCode)
		}
	}
	return nil
}

func defaultOperationForPattern(patternName string) string {
	switch patternName {
	case "AbstractFactory", "Builder", "FactoryMethod", "Prototype", "Singleton":
		return "create_draft"
	case "Adapter", "Bridge", "Composite", "Decorator", "Facade", "Flyweight", "Proxy":
		return "validate_draft"
	case "ChainOfResponsibility", "Command", "Mediator", "Memento", "Observer", "State", "Strategy":
		return "post_journal"
	case "Iterator", "TemplateMethod":
		return "ledger_query"
	case "Visitor":
		return "trial_balance"
	default:
		return "post_journal"
	}
}

func basePatternsForOperation(op string) []string {
	switch op {
	case "create_draft":
		return []string{"Builder", "FactoryMethod", "State"}
	case "validate_draft":
		return []string{"ChainOfResponsibility", "Mediator", "Facade"}
	case "post_journal":
		return []string{"Command", "Observer", "Strategy", "TemplateMethod"}
	case "trial_balance":
		return []string{"Visitor", "Iterator"}
	case "ledger_query":
		return []string{"Iterator", "Proxy", "Bridge"}
	case "create_invoice":
		return []string{"Facade", "Builder", "Adapter", "Composite"}
	case "create_bill":
		return []string{"Facade", "Builder", "Adapter", "Composite"}
	case "apply_payment":
		return []string{"Command", "Strategy", "Composite"}
	case "reverse_entry":
		return []string{"State", "Memento", "Observer"}
	case "lock_period", "close_period":
		return []string{"Command", "State"}
	default:
		return []string{"Facade"}
	}
}

func toDomainDraft(tenantID string, d *pb.JournalDraft) domain.JournalDraft {
	if d == nil {
		return domain.JournalDraft{TenantID: tenantID, DocRef: fmt.Sprintf("AUTO-%d", time.Now().UnixNano()), Lines: []domain.JournalLine{{AccountCode: accountCash, Debit: 1000}, {AccountCode: accountRevenue, Credit: 1000}}}
	}
	lines := make([]domain.JournalLine, 0, len(d.GetLines()))
	for _, l := range d.GetLines() {
		lines = append(lines, domain.JournalLine{AccountCode: l.GetAccountCode(), Debit: l.GetDebit(), Credit: l.GetCredit(), Memo: l.GetMemo()})
	}
	if len(lines) == 0 {
		lines = []domain.JournalLine{{AccountCode: accountCash, Debit: 1000}, {AccountCode: accountRevenue, Credit: 1000}}
	}
	docRef := d.GetDocRef()
	if docRef == "" {
		docRef = fmt.Sprintf("AUTO-%d", time.Now().UnixNano())
	}
	draftID := d.GetDraftId()
	if draftID == "" {
		draftID = fmt.Sprintf("DRAFT-%d", time.Now().UnixNano())
	}
	period := d.GetPeriod()
	if period == "" {
		period = time.Now().UTC().Format("2006-01")
	}
	status := d.GetStatus()
	if status == "" {
		status = "draft"
	}
	return domain.JournalDraft{DraftID: draftID, TenantID: tenantID, DocRef: docRef, JournalType: d.GetJournalType(), Period: period, Lines: lines, Status: status}
}

func sumDraft(d domain.JournalDraft) (float64, float64) {
	var debit, credit float64
	for _, l := range d.Lines {
		debit += l.Debit
		credit += l.Credit
	}
	return debit, credit
}

func sumEntry(e domain.JournalEntry) (float64, float64) {
	var debit, credit float64
	for _, l := range e.Lines {
		debit += l.Debit
		credit += l.Credit
	}
	return debit, credit
}

func (o *Orchestrator) rateForCurrency(ctx context.Context, currency, period string) float64 {
	if currency == "" || strings.EqualFold(currency, "IDR") {
		return 1
	}
	if o.repos.Exchange != nil {
		rate, err := o.repos.Exchange.Rate(ctx, "IDR", currency, period)
		if err == nil && rate > 0 {
			return rate
		}
	}
	return 1
}

func (o *Orchestrator) buildInvoice(ctx context.Context, tenantID, currency string, req *pb.RunPatternRequest) (ar.Invoice, *pb.JournalDraft, error) {
	inv := req.GetInvoice()
	if inv == nil {
		inv = &pb.InvoiceRequest{}
	}
	period := inv.GetPeriod()
	if period == "" {
		period = time.Now().UTC().Format("2006-01")
	}
	var amount float64
	for _, l := range inv.GetLines() {
		amount += l.GetAmount()
	}
	amount += inv.GetTaxAmount()
	rate := o.rateForCurrency(ctx, currency, period)
	amountBase := amount * rate
	invoice := ar.Invoice{InvoiceID: inv.GetInvoiceId(), TenantID: tenantID, CustomerID: inv.GetCustomerId(), DocRef: inv.GetDocRef(), Period: period, Amount: amountBase, Status: ar.InvoiceDraft, CreatedAt: time.Now().UTC()}
	for _, l := range inv.GetLines() {
		invoice.Lines = append(invoice.Lines, ar.InvoiceLine{Item: l.GetItem(), Amount: l.GetAmount() * rate})
	}
	draft := &pb.JournalDraft{DocRef: inv.GetDocRef(), Period: period, Lines: []*pb.JournalLine{{AccountCode: accountAR, Debit: amountBase}, {AccountCode: accountRevenue, Credit: amountBase - (inv.GetTaxAmount() * rate)}}}
	if inv.GetTaxAmount() > 0 {
		draft.Lines = append(draft.Lines, &pb.JournalLine{AccountCode: accountAP, Credit: inv.GetTaxAmount() * rate, Memo: "tax"})
	}
	return invoice, draft, nil
}

func (o *Orchestrator) buildBill(ctx context.Context, tenantID, currency string, req *pb.RunPatternRequest) (ap.Bill, *pb.JournalDraft, error) {
	b := req.GetBill()
	if b == nil {
		b = &pb.BillRequest{}
	}
	period := b.GetPeriod()
	if period == "" {
		period = time.Now().UTC().Format("2006-01")
	}
	var amount float64
	for _, l := range b.GetLines() {
		amount += l.GetAmount()
	}
	amount += b.GetTaxAmount()
	rate := o.rateForCurrency(ctx, currency, period)
	amountBase := amount * rate
	bill := ap.Bill{BillID: b.GetBillId(), TenantID: tenantID, VendorID: b.GetVendorId(), DocRef: b.GetDocRef(), Period: period, Amount: amountBase, Status: ap.BillDraft, CreatedAt: time.Now().UTC()}
	for _, l := range b.GetLines() {
		bill.Lines = append(bill.Lines, ap.BillLine{Item: l.GetItem(), Amount: l.GetAmount() * rate})
	}
	draft := &pb.JournalDraft{DocRef: b.GetDocRef(), Period: period, Lines: []*pb.JournalLine{{AccountCode: accountExpense, Debit: amountBase}, {AccountCode: accountAP, Credit: amountBase}}}
	return bill, draft, nil
}

func (o *Orchestrator) buildPayment(ctx context.Context, tenantID, currency string, req *pb.RunPatternRequest) (payment.Payment, *pb.JournalDraft, error) {
	p := req.GetPayment()
	if p == nil {
		p = &pb.PaymentRequest{}
	}
	allocations := p.GetAllocations()
	var allocSum float64
	for _, a := range allocations {
		allocSum += a.GetAmount()
	}
	amount := p.GetAmount()
	if amount == 0 {
		amount = allocSum
	}
	if allocSum > 0 && abs(amount-allocSum) > 0.01 {
		return payment.Payment{}, nil, errors.New("payment amount does not match allocations")
	}
	rate := o.rateForCurrency(ctx, currency, time.Now().UTC().Format("2006-01"))
	amountBase := amount * rate
	withholding := p.GetWithholdingAmount() * rate

	pay := payment.Payment{PaymentID: p.GetPaymentId(), TenantID: tenantID, DocRef: p.GetDocRef(), Amount: amountBase, CreatedAt: time.Now().UTC()}
	for _, a := range allocations {
		pay.Allocations = append(pay.Allocations, payment.Allocation{ReferenceType: a.GetReferenceType(), ReferenceID: a.GetReferenceId(), Amount: a.GetAmount() * rate})
	}

	var arTotal, apTotal float64
	for _, a := range allocations {
		switch strings.ToLower(a.GetReferenceType()) {
		case "invoice":
			arTotal += a.GetAmount() * rate
		case "bill":
			apTotal += a.GetAmount() * rate
		}
	}
	lines := []*pb.JournalLine{}
	if arTotal > 0 {
		lines = append(lines, &pb.JournalLine{AccountCode: accountAR, Credit: arTotal})
	}
	if apTotal > 0 {
		lines = append(lines, &pb.JournalLine{AccountCode: accountAP, Debit: apTotal})
	}
	cashNet := arTotal - apTotal - withholding
	if cashNet > 0 {
		lines = append(lines, &pb.JournalLine{AccountCode: accountCash, Debit: cashNet})
	} else if cashNet < 0 {
		lines = append(lines, &pb.JournalLine{AccountCode: accountCash, Credit: -cashNet})
	}
	if withholding > 0 {
		lines = append(lines, &pb.JournalLine{AccountCode: accountAP, Credit: withholding, Memo: "withholding"})
	}

	draft := &pb.JournalDraft{DocRef: p.GetDocRef(), Period: time.Now().UTC().Format("2006-01"), Lines: lines}
	return pay, draft, nil
}

func withDraft(req *pb.RunPatternRequest, draft *pb.JournalDraft) *pb.RunPatternRequest {
	cloned := *req
	cloned.Draft = draft
	return &cloned
}

func reverseEntry(entry domain.JournalEntry) domain.JournalEntry {
	lines := make([]domain.JournalLine, 0, len(entry.Lines))
	for _, l := range entry.Lines {
		lines = append(lines, domain.JournalLine{AccountCode: l.AccountCode, Debit: l.Credit, Credit: l.Debit, Memo: "reversal"})
	}
	return domain.JournalEntry{JournalNo: fmt.Sprintf("REV-%d", time.Now().UTC().UnixNano()), TenantID: entry.TenantID, DocRef: entry.DocRef, Period: entry.Period, Lines: lines, PostedAt: time.Now().UTC()}
}

func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}
