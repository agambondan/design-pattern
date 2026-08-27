package usecase

import (
	"context"
	"errors"
	"time"

	port "github.com/agambondan/design-pattern/internal/port/pattern_lab_service"
	accuc "github.com/agambondan/design-pattern/internal/service/usecase/accounting"
	pb "github.com/agambondan/design-pattern/pkg"
)

// callStore matches generated per-method calls.
type callStore interface {
	SaveCall(ctx context.Context, service, method string, request, response any) error
	Ping(ctx context.Context) error
	Close() error
}

type noopCallStore struct{}

func (noopCallStore) SaveCall(context.Context, string, string, any, any) error { return nil }
func (noopCallStore) Ping(context.Context) error                               { return nil }
func (noopCallStore) Close() error                                             { return nil }

// PatternLabServiceUsecase implements PatternLabServiceUsecase.
type PatternLabServiceUsecase struct {
	store callStore
}

// Deps configures usecase dependencies for v2 runtime wiring.
type Deps struct {
	Store       port.PatternResultStore
	Cache       port.CachePort
	Audit       port.AuditPort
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
	CacheTTL    time.Duration
}

// NewPatternLabServiceUsecase creates a usecase using Store-like contract.
func NewPatternLabServiceUsecase(store callStore) *PatternLabServiceUsecase {
	if store == nil {
		store = noopCallStore{}
	}
	return &PatternLabServiceUsecase{store: store}
}

// NewPatternLabServiceUsecaseWithDeps creates a usecase using v2 outbound ports.
func NewPatternLabServiceUsecaseWithDeps(deps Deps) *PatternLabServiceUsecase {
	if deps.CacheTTL <= 0 {
		deps.CacheTTL = 2 * time.Minute
	}
	adapter := &resultStoreAdapter{
		deps: deps,
		orchestrator: accuc.NewOrchestrator(accuc.RepoDeps{
			AccountRepo: deps.AccountRepo,
			JournalRepo: deps.JournalRepo,
			LedgerRepo:  deps.LedgerRepo,
			PeriodRepo:  deps.PeriodRepo,
			InvoiceRepo: deps.InvoiceRepo,
			BillRepo:    deps.BillRepo,
			PaymentRepo: deps.PaymentRepo,
			Queue:       deps.Queue,
			EventBus:    deps.EventBus,
			Exchange:    deps.Exchange,
		}),
	}
	return &PatternLabServiceUsecase{store: adapter}
}

var _ port.PatternLabServiceUsecase = (*PatternLabServiceUsecase)(nil)

type resultStoreAdapter struct {
	deps         Deps
	orchestrator *accuc.Orchestrator
}

func (a *resultStoreAdapter) Ping(ctx context.Context) error {
	if a.deps.Store != nil {
		return a.deps.Store.Ping(ctx)
	}
	return nil
}

func (a *resultStoreAdapter) Close() error {
	if a.deps.Cache != nil {
		_ = a.deps.Cache.Close()
	}
	if a.deps.Audit != nil {
		_ = a.deps.Audit.Close()
	}
	if a.deps.Store != nil {
		return a.deps.Store.Close()
	}
	return nil
}

func (a *resultStoreAdapter) SaveCall(ctx context.Context, service, method string, request, response any) error {
	req, ok := request.(*pb.RunPatternRequest)
	if !ok {
		return errors.New("unexpected request type")
	}
	resp, ok := response.(*pb.RunPatternResponse)
	if !ok {
		return errors.New("unexpected response type")
	}
	patternName := method
	if len(method) > 3 && method[:3] == "Run" {
		patternName = method[3:]
	}
	result, meta, err := a.orchestrator.Execute(ctx, patternName, req)
	if err != nil {
		return err
	}
	result.StorageUsed = "noop"
	if a.deps.Store != nil {
		result.StorageUsed = a.deps.Store.Name()
	}
	result.CacheUsed = "none"
	if a.deps.Cache != nil {
		result.CacheUsed = a.deps.Cache.Name()
	}
	resp.Data = result
	resp.Meta = meta

	if a.deps.Store != nil {
		if err := a.deps.Store.SaveResult(ctx, port.PatternResult{
			PatternName: patternName,
			Category:    patternCategory(patternName),
			Input:       req.GetOperation(),
			Result:      result.GetStatus(),
			TraceID:     newTraceID(),
			StorageUsed: result.GetStorageUsed(),
			CacheUsed:   result.GetCacheUsed(),
			Timestamp:   time.Now().UTC(),
		}); err != nil {
			return err
		}
	}
	if a.deps.Audit != nil {
		if err := a.deps.Audit.SaveCall(ctx, service, method, request, response); err != nil {
			return err
		}
	}
	return nil
}

func patternCategory(pattern string) string {
	switch pattern {
	case "AbstractFactory", "Builder", "FactoryMethod", "Prototype", "Singleton":
		return "creational"
	case "Adapter", "Bridge", "Composite", "Decorator", "Facade", "Flyweight", "Proxy":
		return "structural"
	case "ChainOfResponsibility", "Command", "Iterator", "Mediator", "Memento", "Observer", "State", "Strategy", "TemplateMethod", "Visitor":
		return "behavioral"
	default:
		return "unknown"
	}
}
