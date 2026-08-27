package e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"net/http"
	"testing"
	"time"

	grpcserver "github.com/agambondan/design-pattern/internal/adapter/inbound/grpcserver"
	httpfiber "github.com/agambondan/design-pattern/internal/adapter/inbound/httpfiber"
	grpcclient "github.com/agambondan/design-pattern/internal/adapter/outbound/grpcclient"
	inmemcache "github.com/agambondan/design-pattern/internal/adapters/outbound/cache/inmem"
	sqlaudit "github.com/agambondan/design-pattern/internal/adapters/outbound/sqlite"
	port "github.com/agambondan/design-pattern/internal/port/pattern_lab_service"
	usecase "github.com/agambondan/design-pattern/internal/service/usecase"
	pb "github.com/agambondan/design-pattern/pkg"
	"github.com/gofiber/fiber/v3"
	"google.golang.org/grpc"
)

type memStore struct{}

func (memStore) SaveResult(context.Context, port.PatternResult) error { return nil }
func (memStore) Ping(context.Context) error                           { return nil }
func (memStore) Close() error                                         { return nil }
func (memStore) Name() string                                         { return "mem" }

func sampleInvoiceReq() *pb.RunPatternRequest {
	return &pb.RunPatternRequest{
		Context:   &pb.AccountingContext{TenantId: "t1", ActorId: "u1", Currency: "IDR", CorrelationId: "c1"},
		Operation: "create_invoice",
		Invoice: &pb.InvoiceRequest{
			InvoiceId:  "INV-1",
			CustomerId: "C1",
			DocRef:     "INV-1",
			Period:     "2026-02",
			Lines:      []*pb.InvoiceLine{{Item: "Item", Amount: 1000}},
		},
	}
}

func samplePaymentReq() *pb.RunPatternRequest {
	return &pb.RunPatternRequest{
		Context:   &pb.AccountingContext{TenantId: "t1", ActorId: "u1", Currency: "IDR", CorrelationId: "c1"},
		Operation: "apply_payment",
		Payment: &pb.PaymentRequest{
			PaymentId: "PAY-1",
			DocRef:    "PAY-1",
			Amount:    1000,
			Allocations: []*pb.PaymentAllocation{{
				ReferenceType: "invoice",
				ReferenceId:   "INV-1",
				Amount:        1000,
			}},
		},
	}
}

func sampleReverseReq(docRef string) *pb.RunPatternRequest {
	return &pb.RunPatternRequest{
		Context:   &pb.AccountingContext{TenantId: "t1", ActorId: "u1", Currency: "IDR", CorrelationId: "c1"},
		Operation: "reverse_entry",
		Posting:   &pb.PostingRequest{DocRef: docRef},
	}
}

func sampleReq() *pb.RunPatternRequest {
	return &pb.RunPatternRequest{
		Context: &pb.AccountingContext{TenantId: "t1", ActorId: "u1", Currency: "IDR", CorrelationId: "c1"},
		Draft: &pb.JournalDraft{
			DocRef: "DOC-1",
			Period: "2026-02",
			Lines:  []*pb.JournalLine{{AccountCode: "1000", Debit: 1000}, {AccountCode: "4000", Credit: 1000}},
		},
		Posting:      &pb.PostingRequest{DocRef: "DOC-1", DraftId: "DRAFT-000001"},
		TrialBalance: &pb.TrialBalanceRequest{Period: "2026-02"},
		LedgerQuery:  &pb.LedgerQueryRequest{AccountCode: "1000", Period: "2026-02"},
	}
}

func TestGRPCAndRESTParity_All22Patterns(t *testing.T) {
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}

	audit, err := sqlaudit.New("file::memory:?cache=shared")
	if err != nil {
		t.Fatalf("audit: %v", err)
	}
	defer audit.Close()

	uc := usecase.NewPatternLabServiceUsecaseWithDeps(usecase.Deps{
		Store:    memStore{},
		Cache:    inmemcache.New(),
		Audit:    audit,
		CacheTTL: time.Minute,
	})

	srv := grpc.NewServer()
	grpcserver.Register(srv, grpcserver.Deps{PatternLabService: uc})
	go srv.Serve(lis)
	defer srv.Stop()

	gclient, err := grpcclient.New(lis.Addr().String(), grpcclient.Options{Timeout: 2 * time.Second, RetryAttempts: 1})
	if err != nil {
		t.Fatalf("grpc client: %v", err)
	}
	defer gclient.Close()

	h, err := httpfiber.New(lis.Addr().String(), grpcclient.Options{Timeout: 2 * time.Second, RetryAttempts: 1})
	if err != nil {
		t.Fatalf("http handler: %v", err)
	}
	defer h.Close()

	app := fiber.New()
	h.Register(app)

	postReq := sampleReq()
	postReq.Operation = "post_journal"
	postReq.Draft.DraftId = "DRAFT-REV"
	postReq.Draft.DocRef = "REV-1"
	postReq.Posting = &pb.PostingRequest{DocRef: "REV-1", DraftId: "DRAFT-REV"}
	_, _ = gclient.PatternLabServiceRunCommand(context.Background(), postReq)

	tests := []struct {
		name string
		grpc func(context.Context) (string, error)
		path string
	}{
		{"abstract_factory", func(ctx context.Context) (string, error) {
			r, e := gclient.PatternLabServiceRunAbstractFactory(ctx, sampleReq())
			if e != nil {
				return "", e
			}
			return r.GetData().GetStatus(), nil
		}, "/v1/patternlabservice/runabstractfactory"},
		{"builder", func(ctx context.Context) (string, error) {
			r, e := gclient.PatternLabServiceRunBuilder(ctx, sampleReq())
			if e != nil {
				return "", e
			}
			return r.GetData().GetStatus(), nil
		}, "/v1/patternlabservice/runbuilder"},
		{"factory_method", func(ctx context.Context) (string, error) {
			r, e := gclient.PatternLabServiceRunFactoryMethod(ctx, sampleReq())
			if e != nil {
				return "", e
			}
			return r.GetData().GetStatus(), nil
		}, "/v1/patternlabservice/runfactorymethod"},
		{"prototype", func(ctx context.Context) (string, error) {
			r, e := gclient.PatternLabServiceRunPrototype(ctx, sampleReq())
			if e != nil {
				return "", e
			}
			return r.GetData().GetStatus(), nil
		}, "/v1/patternlabservice/runprototype"},
		{"singleton", func(ctx context.Context) (string, error) {
			r, e := gclient.PatternLabServiceRunSingleton(ctx, sampleReq())
			if e != nil {
				return "", e
			}
			return r.GetData().GetStatus(), nil
		}, "/v1/patternlabservice/runsingleton"},
		{"adapter", func(ctx context.Context) (string, error) {
			r, e := gclient.PatternLabServiceRunAdapter(ctx, sampleReq())
			if e != nil {
				return "", e
			}
			return r.GetData().GetStatus(), nil
		}, "/v1/patternlabservice/runadapter"},
		{"bridge", func(ctx context.Context) (string, error) {
			r, e := gclient.PatternLabServiceRunBridge(ctx, sampleReq())
			if e != nil {
				return "", e
			}
			return r.GetData().GetStatus(), nil
		}, "/v1/patternlabservice/runbridge"},
		{"composite", func(ctx context.Context) (string, error) {
			r, e := gclient.PatternLabServiceRunComposite(ctx, sampleReq())
			if e != nil {
				return "", e
			}
			return r.GetData().GetStatus(), nil
		}, "/v1/patternlabservice/runcomposite"},
		{"decorator", func(ctx context.Context) (string, error) {
			r, e := gclient.PatternLabServiceRunDecorator(ctx, sampleReq())
			if e != nil {
				return "", e
			}
			return r.GetData().GetStatus(), nil
		}, "/v1/patternlabservice/rundecorator"},
		{"facade", func(ctx context.Context) (string, error) {
			r, e := gclient.PatternLabServiceRunFacade(ctx, sampleReq())
			if e != nil {
				return "", e
			}
			return r.GetData().GetStatus(), nil
		}, "/v1/patternlabservice/runfacade"},
		{"flyweight", func(ctx context.Context) (string, error) {
			r, e := gclient.PatternLabServiceRunFlyweight(ctx, sampleReq())
			if e != nil {
				return "", e
			}
			return r.GetData().GetStatus(), nil
		}, "/v1/patternlabservice/runflyweight"},
		{"proxy", func(ctx context.Context) (string, error) {
			r, e := gclient.PatternLabServiceRunProxy(ctx, sampleReq())
			if e != nil {
				return "", e
			}
			return r.GetData().GetStatus(), nil
		}, "/v1/patternlabservice/runproxy"},
		{"chain", func(ctx context.Context) (string, error) {
			r, e := gclient.PatternLabServiceRunChainOfResponsibility(ctx, sampleReq())
			if e != nil {
				return "", e
			}
			return r.GetData().GetStatus(), nil
		}, "/v1/patternlabservice/runchainofresponsibility"},
		{"command", func(ctx context.Context) (string, error) {
			r, e := gclient.PatternLabServiceRunCommand(ctx, sampleReq())
			if e != nil {
				return "", e
			}
			return r.GetData().GetStatus(), nil
		}, "/v1/patternlabservice/runcommand"},
		{"iterator", func(ctx context.Context) (string, error) {
			r, e := gclient.PatternLabServiceRunIterator(ctx, sampleReq())
			if e != nil {
				return "", e
			}
			return r.GetData().GetStatus(), nil
		}, "/v1/patternlabservice/runiterator"},
		{"mediator", func(ctx context.Context) (string, error) {
			r, e := gclient.PatternLabServiceRunMediator(ctx, sampleReq())
			if e != nil {
				return "", e
			}
			return r.GetData().GetStatus(), nil
		}, "/v1/patternlabservice/runmediator"},
		{"memento", func(ctx context.Context) (string, error) {
			r, e := gclient.PatternLabServiceRunMemento(ctx, sampleReq())
			if e != nil {
				return "", e
			}
			return r.GetData().GetStatus(), nil
		}, "/v1/patternlabservice/runmemento"},
		{"observer", func(ctx context.Context) (string, error) {
			r, e := gclient.PatternLabServiceRunObserver(ctx, sampleReq())
			if e != nil {
				return "", e
			}
			return r.GetData().GetStatus(), nil
		}, "/v1/patternlabservice/runobserver"},
		{"state", func(ctx context.Context) (string, error) {
			r, e := gclient.PatternLabServiceRunState(ctx, sampleReq())
			if e != nil {
				return "", e
			}
			return r.GetData().GetStatus(), nil
		}, "/v1/patternlabservice/runstate"},
		{"strategy", func(ctx context.Context) (string, error) {
			r, e := gclient.PatternLabServiceRunStrategy(ctx, sampleReq())
			if e != nil {
				return "", e
			}
			return r.GetData().GetStatus(), nil
		}, "/v1/patternlabservice/runstrategy"},
		{"template", func(ctx context.Context) (string, error) {
			r, e := gclient.PatternLabServiceRunTemplateMethod(ctx, sampleReq())
			if e != nil {
				return "", e
			}
			return r.GetData().GetStatus(), nil
		}, "/v1/patternlabservice/runtemplatemethod"},
		{"visitor", func(ctx context.Context) (string, error) {
			r, e := gclient.PatternLabServiceRunVisitor(ctx, sampleReq())
			if e != nil {
				return "", e
			}
			return r.GetData().GetStatus(), nil
		}, "/v1/patternlabservice/runvisitor"},
	}

	for _, tt := range tests {
		grpcName, err := tt.grpc(context.Background())
		if err != nil {
			t.Fatalf("grpc %s failed: %v", tt.name, err)
		}

		body, _ := json.Marshal(sampleReq())
		req, _ := http.NewRequest(http.MethodPost, tt.path, bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("rest %s failed: %v", tt.name, err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("rest %s unexpected status: %d", tt.name, resp.StatusCode)
		}
		var payload struct {
			Data struct {
				Status string `json:"status"`
			} `json:"data"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
			t.Fatalf("decode rest %s: %v", tt.name, err)
		}
		if payload.Data.Status != grpcName {
			t.Fatalf("parity mismatch %s grpc=%s rest=%s", tt.name, grpcName, payload.Data.Status)
		}
	}
}
