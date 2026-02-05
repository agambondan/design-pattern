package accounting

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	domain "github.com/agambondan/design-pattern/internal/domain/accounting"
	port "github.com/agambondan/design-pattern/internal/port/pattern_lab_service"
	pb "github.com/agambondan/design-pattern/pkg"
)

type RepoDeps struct {
	AccountRepo port.AccountRepository
	JournalRepo port.JournalRepository
	LedgerRepo  port.LedgerRepository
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
	_ = deps.AccountRepo.Upsert(context.Background(), "default-tenant", domain.Account{Code: "1000", Name: "Cash", Type: "asset", NormalBalance: "debit", IsActive: true})
	_ = deps.AccountRepo.Upsert(context.Background(), "default-tenant", domain.Account{Code: "2000", Name: "Revenue", Type: "income", NormalBalance: "credit", IsActive: true})
	_ = deps.AccountRepo.Upsert(context.Background(), "default-tenant", domain.Account{Code: "3000", Name: "Expense", Type: "expense", NormalBalance: "debit", IsActive: true})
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
		return o.executeDB(ctx, actx.TenantId, op, req, res, meta)
	}
	return o.executeMemory(ctx, actx.TenantId, op, req, res, meta)
}

func (o *Orchestrator) executeMemory(_ context.Context, tenantID, op string, req *pb.RunPatternRequest, res *pb.AccountingResult, meta *pb.PatternExecutionMeta) (*pb.AccountingResult, *pb.PatternExecutionMeta, error) {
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
	default:
		return nil, meta, fmt.Errorf("unsupported operation: %s", op)
	}
	return res, meta, nil
}

func (o *Orchestrator) executeDB(ctx context.Context, tenantID, op string, req *pb.RunPatternRequest, res *pb.AccountingResult, meta *pb.PatternExecutionMeta) (*pb.AccountingResult, *pb.PatternExecutionMeta, error) {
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
	default:
		return []string{"Facade"}
	}
}

func toDomainDraft(tenantID string, d *pb.JournalDraft) domain.JournalDraft {
	if d == nil {
		return domain.JournalDraft{TenantID: tenantID, DocRef: fmt.Sprintf("AUTO-%d", time.Now().UnixNano()), Lines: []domain.JournalLine{{AccountCode: "1000", Debit: 1000}, {AccountCode: "2000", Credit: 1000}}}
	}
	lines := make([]domain.JournalLine, 0, len(d.GetLines()))
	for _, l := range d.GetLines() {
		lines = append(lines, domain.JournalLine{AccountCode: l.GetAccountCode(), Debit: l.GetDebit(), Credit: l.GetCredit(), Memo: l.GetMemo()})
	}
	if len(lines) == 0 {
		lines = []domain.JournalLine{{AccountCode: "1000", Debit: 1000}, {AccountCode: "2000", Credit: 1000}}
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
