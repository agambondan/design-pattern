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

	tests := []struct {
		name string
		grpc func(context.Context) (string, error)
		path string
	}{
		{"abstract_factory", func(ctx context.Context) (string, error) {
			r, e := gclient.PatternLabServiceRunAbstractFactory(ctx, &pb.RunAbstractFactoryRequest{Input: "x"})
			if e != nil {
				return "", e
			}
			return r.GetData().GetPatternName(), nil
		}, "/v1/patternlabservice/runabstractfactory"},
		{"builder", func(ctx context.Context) (string, error) {
			r, e := gclient.PatternLabServiceRunBuilder(ctx, &pb.RunBuilderRequest{Input: "x"})
			if e != nil {
				return "", e
			}
			return r.GetData().GetPatternName(), nil
		}, "/v1/patternlabservice/runbuilder"},
		{"factory_method", func(ctx context.Context) (string, error) {
			r, e := gclient.PatternLabServiceRunFactoryMethod(ctx, &pb.RunFactoryMethodRequest{Input: "x"})
			if e != nil {
				return "", e
			}
			return r.GetData().GetPatternName(), nil
		}, "/v1/patternlabservice/runfactorymethod"},
		{"prototype", func(ctx context.Context) (string, error) {
			r, e := gclient.PatternLabServiceRunPrototype(ctx, &pb.RunPrototypeRequest{Input: "x"})
			if e != nil {
				return "", e
			}
			return r.GetData().GetPatternName(), nil
		}, "/v1/patternlabservice/runprototype"},
		{"singleton", func(ctx context.Context) (string, error) {
			r, e := gclient.PatternLabServiceRunSingleton(ctx, &pb.RunSingletonRequest{Input: "x"})
			if e != nil {
				return "", e
			}
			return r.GetData().GetPatternName(), nil
		}, "/v1/patternlabservice/runsingleton"},
		{"adapter", func(ctx context.Context) (string, error) {
			r, e := gclient.PatternLabServiceRunAdapter(ctx, &pb.RunAdapterRequest{Input: "x"})
			if e != nil {
				return "", e
			}
			return r.GetData().GetPatternName(), nil
		}, "/v1/patternlabservice/runadapter"},
		{"bridge", func(ctx context.Context) (string, error) {
			r, e := gclient.PatternLabServiceRunBridge(ctx, &pb.RunBridgeRequest{Input: "x"})
			if e != nil {
				return "", e
			}
			return r.GetData().GetPatternName(), nil
		}, "/v1/patternlabservice/runbridge"},
		{"composite", func(ctx context.Context) (string, error) {
			r, e := gclient.PatternLabServiceRunComposite(ctx, &pb.RunCompositeRequest{Input: "x"})
			if e != nil {
				return "", e
			}
			return r.GetData().GetPatternName(), nil
		}, "/v1/patternlabservice/runcomposite"},
		{"decorator", func(ctx context.Context) (string, error) {
			r, e := gclient.PatternLabServiceRunDecorator(ctx, &pb.RunDecoratorRequest{Input: "x"})
			if e != nil {
				return "", e
			}
			return r.GetData().GetPatternName(), nil
		}, "/v1/patternlabservice/rundecorator"},
		{"facade", func(ctx context.Context) (string, error) {
			r, e := gclient.PatternLabServiceRunFacade(ctx, &pb.RunFacadeRequest{Input: "x"})
			if e != nil {
				return "", e
			}
			return r.GetData().GetPatternName(), nil
		}, "/v1/patternlabservice/runfacade"},
		{"flyweight", func(ctx context.Context) (string, error) {
			r, e := gclient.PatternLabServiceRunFlyweight(ctx, &pb.RunFlyweightRequest{Input: "x"})
			if e != nil {
				return "", e
			}
			return r.GetData().GetPatternName(), nil
		}, "/v1/patternlabservice/runflyweight"},
		{"proxy", func(ctx context.Context) (string, error) {
			r, e := gclient.PatternLabServiceRunProxy(ctx, &pb.RunProxyRequest{Input: "x"})
			if e != nil {
				return "", e
			}
			return r.GetData().GetPatternName(), nil
		}, "/v1/patternlabservice/runproxy"},
		{"chain", func(ctx context.Context) (string, error) {
			r, e := gclient.PatternLabServiceRunChainOfResponsibility(ctx, &pb.RunChainOfResponsibilityRequest{Input: "x"})
			if e != nil {
				return "", e
			}
			return r.GetData().GetPatternName(), nil
		}, "/v1/patternlabservice/runchainofresponsibility"},
		{"command", func(ctx context.Context) (string, error) {
			r, e := gclient.PatternLabServiceRunCommand(ctx, &pb.RunCommandRequest{Input: "x"})
			if e != nil {
				return "", e
			}
			return r.GetData().GetPatternName(), nil
		}, "/v1/patternlabservice/runcommand"},
		{"iterator", func(ctx context.Context) (string, error) {
			r, e := gclient.PatternLabServiceRunIterator(ctx, &pb.RunIteratorRequest{Input: "x"})
			if e != nil {
				return "", e
			}
			return r.GetData().GetPatternName(), nil
		}, "/v1/patternlabservice/runiterator"},
		{"mediator", func(ctx context.Context) (string, error) {
			r, e := gclient.PatternLabServiceRunMediator(ctx, &pb.RunMediatorRequest{Input: "x"})
			if e != nil {
				return "", e
			}
			return r.GetData().GetPatternName(), nil
		}, "/v1/patternlabservice/runmediator"},
		{"memento", func(ctx context.Context) (string, error) {
			r, e := gclient.PatternLabServiceRunMemento(ctx, &pb.RunMementoRequest{Input: "x"})
			if e != nil {
				return "", e
			}
			return r.GetData().GetPatternName(), nil
		}, "/v1/patternlabservice/runmemento"},
		{"observer", func(ctx context.Context) (string, error) {
			r, e := gclient.PatternLabServiceRunObserver(ctx, &pb.RunObserverRequest{Input: "x"})
			if e != nil {
				return "", e
			}
			return r.GetData().GetPatternName(), nil
		}, "/v1/patternlabservice/runobserver"},
		{"state", func(ctx context.Context) (string, error) {
			r, e := gclient.PatternLabServiceRunState(ctx, &pb.RunStateRequest{Input: "x"})
			if e != nil {
				return "", e
			}
			return r.GetData().GetPatternName(), nil
		}, "/v1/patternlabservice/runstate"},
		{"strategy", func(ctx context.Context) (string, error) {
			r, e := gclient.PatternLabServiceRunStrategy(ctx, &pb.RunStrategyRequest{Input: "x"})
			if e != nil {
				return "", e
			}
			return r.GetData().GetPatternName(), nil
		}, "/v1/patternlabservice/runstrategy"},
		{"template", func(ctx context.Context) (string, error) {
			r, e := gclient.PatternLabServiceRunTemplateMethod(ctx, &pb.RunTemplateMethodRequest{Input: "x"})
			if e != nil {
				return "", e
			}
			return r.GetData().GetPatternName(), nil
		}, "/v1/patternlabservice/runtemplatemethod"},
		{"visitor", func(ctx context.Context) (string, error) {
			r, e := gclient.PatternLabServiceRunVisitor(ctx, &pb.RunVisitorRequest{Input: "x"})
			if e != nil {
				return "", e
			}
			return r.GetData().GetPatternName(), nil
		}, "/v1/patternlabservice/runvisitor"},
	}

	for _, tt := range tests {
		grpcName, err := tt.grpc(context.Background())
		if err != nil {
			t.Fatalf("grpc %s failed: %v", tt.name, err)
		}

		body, _ := json.Marshal(map[string]string{"input": "x"})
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
				PatternName string `json:"patternName"`
			} `json:"data"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
			t.Fatalf("decode rest %s: %v", tt.name, err)
		}
		if payload.Data.PatternName != grpcName {
			t.Fatalf("parity mismatch %s grpc=%s rest=%s", tt.name, grpcName, payload.Data.PatternName)
		}
	}
}
