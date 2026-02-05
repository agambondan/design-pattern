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

func TestUsecase_RunAllMethods(t *testing.T) {
	store := &memStore{}
	audit := &memAudit{}
	uc := NewPatternLabServiceUsecaseWithDeps(Deps{Store: store, Audit: audit})

	runners := []func(context.Context) error{
		func(ctx context.Context) error {
			_, err := uc.RunAbstractFactory(ctx, &pb.RunAbstractFactoryRequest{Input: "x"})
			return err
		},
		func(ctx context.Context) error {
			_, err := uc.RunBuilder(ctx, &pb.RunBuilderRequest{Input: "x"})
			return err
		},
		func(ctx context.Context) error {
			_, err := uc.RunFactoryMethod(ctx, &pb.RunFactoryMethodRequest{Input: "x"})
			return err
		},
		func(ctx context.Context) error {
			_, err := uc.RunPrototype(ctx, &pb.RunPrototypeRequest{Input: "x"})
			return err
		},
		func(ctx context.Context) error {
			_, err := uc.RunSingleton(ctx, &pb.RunSingletonRequest{Input: "x"})
			return err
		},
		func(ctx context.Context) error {
			_, err := uc.RunAdapter(ctx, &pb.RunAdapterRequest{Input: "x"})
			return err
		},
		func(ctx context.Context) error {
			_, err := uc.RunBridge(ctx, &pb.RunBridgeRequest{Input: "x"})
			return err
		},
		func(ctx context.Context) error {
			_, err := uc.RunComposite(ctx, &pb.RunCompositeRequest{Input: "x"})
			return err
		},
		func(ctx context.Context) error {
			_, err := uc.RunDecorator(ctx, &pb.RunDecoratorRequest{Input: "x"})
			return err
		},
		func(ctx context.Context) error {
			_, err := uc.RunFacade(ctx, &pb.RunFacadeRequest{Input: "x"})
			return err
		},
		func(ctx context.Context) error {
			_, err := uc.RunFlyweight(ctx, &pb.RunFlyweightRequest{Input: "x"})
			return err
		},
		func(ctx context.Context) error {
			_, err := uc.RunProxy(ctx, &pb.RunProxyRequest{Input: "x"})
			return err
		},
		func(ctx context.Context) error {
			_, err := uc.RunChainOfResponsibility(ctx, &pb.RunChainOfResponsibilityRequest{Input: "x"})
			return err
		},
		func(ctx context.Context) error {
			_, err := uc.RunCommand(ctx, &pb.RunCommandRequest{Input: "x"})
			return err
		},
		func(ctx context.Context) error {
			_, err := uc.RunIterator(ctx, &pb.RunIteratorRequest{Input: "x"})
			return err
		},
		func(ctx context.Context) error {
			_, err := uc.RunMediator(ctx, &pb.RunMediatorRequest{Input: "x"})
			return err
		},
		func(ctx context.Context) error {
			_, err := uc.RunMemento(ctx, &pb.RunMementoRequest{Input: "x"})
			return err
		},
		func(ctx context.Context) error {
			_, err := uc.RunObserver(ctx, &pb.RunObserverRequest{Input: "x"})
			return err
		},
		func(ctx context.Context) error {
			_, err := uc.RunState(ctx, &pb.RunStateRequest{Input: "x"})
			return err
		},
		func(ctx context.Context) error {
			_, err := uc.RunStrategy(ctx, &pb.RunStrategyRequest{Input: "x"})
			return err
		},
		func(ctx context.Context) error {
			_, err := uc.RunTemplateMethod(ctx, &pb.RunTemplateMethodRequest{Input: "x"})
			return err
		},
		func(ctx context.Context) error {
			_, err := uc.RunVisitor(ctx, &pb.RunVisitorRequest{Input: "x"})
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
	_, err := uc.RunAbstractFactory(context.Background(), &pb.RunAbstractFactoryRequest{Input: "x"})
	if err == nil {
		t.Fatal("expected error")
	}
}
