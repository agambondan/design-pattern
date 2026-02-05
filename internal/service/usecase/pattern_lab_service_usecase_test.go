package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	port "github.com/agambondan/design-pattern/internal/port/pattern_lab_service"
	pb "github.com/agambondan/design-pattern/pkg"
)

type memStore struct {
	items []port.PatternResult
	err   error
}

func (m *memStore) SaveResult(_ context.Context, result port.PatternResult) error {
	if m.err != nil {
		return m.err
	}
	m.items = append(m.items, result)
	return nil
}
func (m *memStore) Ping(context.Context) error { return nil }
func (m *memStore) Close() error               { return nil }
func (m *memStore) Name() string               { return "mem" }

type memAudit struct{ calls int }

func (m *memAudit) SaveCall(context.Context, string, string, any, any) error { m.calls++; return nil }
func (m *memAudit) Ping(context.Context) error                               { return nil }
func (m *memAudit) Close() error                                             { return nil }
func (m *memAudit) Name() string                                             { return "audit" }

func sampleReq() *pb.RunPatternRequest {
	return &pb.RunPatternRequest{
		Context: &pb.AccountingContext{TenantId: "t1", ActorId: "u1", Currency: "IDR"},
		Draft: &pb.JournalDraft{
			DocRef: "DOC-UT",
			Period: "2026-02",
			Lines: []*pb.JournalLine{
				{AccountCode: "1000", Debit: 1000},
				{AccountCode: "2000", Credit: 1000},
			},
		},
		Posting:      &pb.PostingRequest{DocRef: "DOC-UT", DraftId: "DRAFT-000001"},
		TrialBalance: &pb.TrialBalanceRequest{Period: "2026-02"},
		LedgerQuery:  &pb.LedgerQueryRequest{AccountCode: "1000", Period: "2026-02"},
	}
}

func TestUsecase_RunAllMethods(t *testing.T) {
	store := &memStore{}
	audit := &memAudit{}
	uc := NewPatternLabServiceUsecaseWithDeps(Deps{Store: store, Audit: audit})

	runners := []func(context.Context) error{
		func(ctx context.Context) error {
			_, err := uc.RunAbstractFactory(ctx, sampleReq())
			return err
		},
		func(ctx context.Context) error {
			_, err := uc.RunBuilder(ctx, sampleReq())
			return err
		},
		func(ctx context.Context) error {
			_, err := uc.RunFactoryMethod(ctx, sampleReq())
			return err
		},
		func(ctx context.Context) error {
			_, err := uc.RunPrototype(ctx, sampleReq())
			return err
		},
		func(ctx context.Context) error {
			_, err := uc.RunSingleton(ctx, sampleReq())
			return err
		},
		func(ctx context.Context) error {
			_, err := uc.RunAdapter(ctx, sampleReq())
			return err
		},
		func(ctx context.Context) error {
			_, err := uc.RunBridge(ctx, sampleReq())
			return err
		},
		func(ctx context.Context) error {
			_, err := uc.RunComposite(ctx, sampleReq())
			return err
		},
		func(ctx context.Context) error {
			_, err := uc.RunDecorator(ctx, sampleReq())
			return err
		},
		func(ctx context.Context) error {
			_, err := uc.RunFacade(ctx, sampleReq())
			return err
		},
		func(ctx context.Context) error {
			_, err := uc.RunFlyweight(ctx, sampleReq())
			return err
		},
		func(ctx context.Context) error {
			_, err := uc.RunProxy(ctx, sampleReq())
			return err
		},
		func(ctx context.Context) error {
			_, err := uc.RunChainOfResponsibility(ctx, sampleReq())
			return err
		},
		func(ctx context.Context) error {
			_, err := uc.RunCommand(ctx, sampleReq())
			return err
		},
		func(ctx context.Context) error {
			_, err := uc.RunIterator(ctx, sampleReq())
			return err
		},
		func(ctx context.Context) error {
			_, err := uc.RunMediator(ctx, sampleReq())
			return err
		},
		func(ctx context.Context) error {
			_, err := uc.RunMemento(ctx, sampleReq())
			return err
		},
		func(ctx context.Context) error {
			_, err := uc.RunObserver(ctx, sampleReq())
			return err
		},
		func(ctx context.Context) error {
			_, err := uc.RunState(ctx, sampleReq())
			return err
		},
		func(ctx context.Context) error {
			_, err := uc.RunStrategy(ctx, sampleReq())
			return err
		},
		func(ctx context.Context) error {
			_, err := uc.RunTemplateMethod(ctx, sampleReq())
			return err
		},
		func(ctx context.Context) error {
			_, err := uc.RunVisitor(ctx, sampleReq())
			return err
		},
	}

	for i, run := range runners {
		if err := run(context.Background()); err != nil {
			t.Fatalf("runner %d failed: %v", i, err)
		}
	}

	if len(store.items) != 22 {
		t.Fatalf("expected 22 saved results, got %d", len(store.items))
	}
	if audit.calls != 22 {
		t.Fatalf("expected 22 audit calls, got %d", audit.calls)
	}
}

func TestUsecase_StoreError(t *testing.T) {
	store := &memStore{err: errors.New("boom")}
	uc := NewPatternLabServiceUsecaseWithDeps(Deps{Store: store, CacheTTL: time.Second})
	_, err := uc.RunAbstractFactory(context.Background(), sampleReq())
	if err == nil {
		t.Fatal("expected error")
	}
}
