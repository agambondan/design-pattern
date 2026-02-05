package grpcclient

import (
	"context"
	"time"

	"github.com/agambondan/design-pattern/internal/common/logger"
	"github.com/agambondan/design-pattern/internal/common/observability"

	pb "github.com/agambondan/design-pattern/pkg"

	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
)

// Options configures gRPC client behavior.
type Options struct {
	Timeout       time.Duration
	RetryAttempts int
	RetryBackoff  time.Duration
}

// Client wraps gRPC clients for the gateway.
type Client struct {
	addr string
	conn *grpc.ClientConn
	opts Options
}

// New creates a new gRPC client wrapper.
func New(addr string, opts Options) (*Client, error) {
	opts = normalizeOptions(opts)

	conn, err := grpc.NewClient(
		addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithStatsHandler(observability.ClientStatsHandler()),
		grpc.WithChainUnaryInterceptor(
			clientUnaryTimeout(opts.Timeout),
			clientUnaryLogger(),
			observability.UnaryClientMetricsInterceptor(),
		),
	)
	if err != nil {
		return nil, err
	}
	return &Client{addr: addr, conn: conn, opts: opts}, nil
}

// Addr returns the configured gRPC address.
func (c *Client) Addr() string {
	return c.addr
}

// Close releases the gRPC connection.
func (c *Client) Close() error {
	if c.conn == nil {
		return nil
	}
	return c.conn.Close()
}

// HealthCheck checks gRPC health status.
func (c *Client) HealthCheck(ctx context.Context) error {
	_, err := withRetry(ctx, c.opts.RetryAttempts, c.opts.RetryBackoff, func(ctx context.Context) (struct{}, error) {
		client := grpc_health_v1.NewHealthClient(c.conn)
		_, err := client.Check(ctx, &grpc_health_v1.HealthCheckRequest{})
		return struct{}{}, err
	})
	return err
}

// PatternLabService/RunAbstractFactory calls the gRPC method.
func (c *Client) PatternLabServiceRunAbstractFactory(ctx context.Context, req *pb.RunAbstractFactoryRequest) (*pb.RunAbstractFactoryResponse, error) {
	return withRetry(ctx, c.opts.RetryAttempts, c.opts.RetryBackoff, func(ctx context.Context) (*pb.RunAbstractFactoryResponse, error) {
		client := pb.NewPatternLabServiceClient(c.conn)
		return client.RunAbstractFactory(ctx, req)
	})
}

// PatternLabService/RunBuilder calls the gRPC method.
func (c *Client) PatternLabServiceRunBuilder(ctx context.Context, req *pb.RunBuilderRequest) (*pb.RunBuilderResponse, error) {
	return withRetry(ctx, c.opts.RetryAttempts, c.opts.RetryBackoff, func(ctx context.Context) (*pb.RunBuilderResponse, error) {
		client := pb.NewPatternLabServiceClient(c.conn)
		return client.RunBuilder(ctx, req)
	})
}

// PatternLabService/RunFactoryMethod calls the gRPC method.
func (c *Client) PatternLabServiceRunFactoryMethod(ctx context.Context, req *pb.RunFactoryMethodRequest) (*pb.RunFactoryMethodResponse, error) {
	return withRetry(ctx, c.opts.RetryAttempts, c.opts.RetryBackoff, func(ctx context.Context) (*pb.RunFactoryMethodResponse, error) {
		client := pb.NewPatternLabServiceClient(c.conn)
		return client.RunFactoryMethod(ctx, req)
	})
}

// PatternLabService/RunPrototype calls the gRPC method.
func (c *Client) PatternLabServiceRunPrototype(ctx context.Context, req *pb.RunPrototypeRequest) (*pb.RunPrototypeResponse, error) {
	return withRetry(ctx, c.opts.RetryAttempts, c.opts.RetryBackoff, func(ctx context.Context) (*pb.RunPrototypeResponse, error) {
		client := pb.NewPatternLabServiceClient(c.conn)
		return client.RunPrototype(ctx, req)
	})
}

// PatternLabService/RunSingleton calls the gRPC method.
func (c *Client) PatternLabServiceRunSingleton(ctx context.Context, req *pb.RunSingletonRequest) (*pb.RunSingletonResponse, error) {
	return withRetry(ctx, c.opts.RetryAttempts, c.opts.RetryBackoff, func(ctx context.Context) (*pb.RunSingletonResponse, error) {
		client := pb.NewPatternLabServiceClient(c.conn)
		return client.RunSingleton(ctx, req)
	})
}

// PatternLabService/RunAdapter calls the gRPC method.
func (c *Client) PatternLabServiceRunAdapter(ctx context.Context, req *pb.RunAdapterRequest) (*pb.RunAdapterResponse, error) {
	return withRetry(ctx, c.opts.RetryAttempts, c.opts.RetryBackoff, func(ctx context.Context) (*pb.RunAdapterResponse, error) {
		client := pb.NewPatternLabServiceClient(c.conn)
		return client.RunAdapter(ctx, req)
	})
}

// PatternLabService/RunBridge calls the gRPC method.
func (c *Client) PatternLabServiceRunBridge(ctx context.Context, req *pb.RunBridgeRequest) (*pb.RunBridgeResponse, error) {
	return withRetry(ctx, c.opts.RetryAttempts, c.opts.RetryBackoff, func(ctx context.Context) (*pb.RunBridgeResponse, error) {
		client := pb.NewPatternLabServiceClient(c.conn)
		return client.RunBridge(ctx, req)
	})
}

// PatternLabService/RunComposite calls the gRPC method.
func (c *Client) PatternLabServiceRunComposite(ctx context.Context, req *pb.RunCompositeRequest) (*pb.RunCompositeResponse, error) {
	return withRetry(ctx, c.opts.RetryAttempts, c.opts.RetryBackoff, func(ctx context.Context) (*pb.RunCompositeResponse, error) {
		client := pb.NewPatternLabServiceClient(c.conn)
		return client.RunComposite(ctx, req)
	})
}

// PatternLabService/RunDecorator calls the gRPC method.
func (c *Client) PatternLabServiceRunDecorator(ctx context.Context, req *pb.RunDecoratorRequest) (*pb.RunDecoratorResponse, error) {
	return withRetry(ctx, c.opts.RetryAttempts, c.opts.RetryBackoff, func(ctx context.Context) (*pb.RunDecoratorResponse, error) {
		client := pb.NewPatternLabServiceClient(c.conn)
		return client.RunDecorator(ctx, req)
	})
}

// PatternLabService/RunFacade calls the gRPC method.
func (c *Client) PatternLabServiceRunFacade(ctx context.Context, req *pb.RunFacadeRequest) (*pb.RunFacadeResponse, error) {
	return withRetry(ctx, c.opts.RetryAttempts, c.opts.RetryBackoff, func(ctx context.Context) (*pb.RunFacadeResponse, error) {
		client := pb.NewPatternLabServiceClient(c.conn)
		return client.RunFacade(ctx, req)
	})
}

// PatternLabService/RunFlyweight calls the gRPC method.
func (c *Client) PatternLabServiceRunFlyweight(ctx context.Context, req *pb.RunFlyweightRequest) (*pb.RunFlyweightResponse, error) {
	return withRetry(ctx, c.opts.RetryAttempts, c.opts.RetryBackoff, func(ctx context.Context) (*pb.RunFlyweightResponse, error) {
		client := pb.NewPatternLabServiceClient(c.conn)
		return client.RunFlyweight(ctx, req)
	})
}

// PatternLabService/RunProxy calls the gRPC method.
func (c *Client) PatternLabServiceRunProxy(ctx context.Context, req *pb.RunProxyRequest) (*pb.RunProxyResponse, error) {
	return withRetry(ctx, c.opts.RetryAttempts, c.opts.RetryBackoff, func(ctx context.Context) (*pb.RunProxyResponse, error) {
		client := pb.NewPatternLabServiceClient(c.conn)
		return client.RunProxy(ctx, req)
	})
}

// PatternLabService/RunChainOfResponsibility calls the gRPC method.
func (c *Client) PatternLabServiceRunChainOfResponsibility(ctx context.Context, req *pb.RunChainOfResponsibilityRequest) (*pb.RunChainOfResponsibilityResponse, error) {
	return withRetry(ctx, c.opts.RetryAttempts, c.opts.RetryBackoff, func(ctx context.Context) (*pb.RunChainOfResponsibilityResponse, error) {
		client := pb.NewPatternLabServiceClient(c.conn)
		return client.RunChainOfResponsibility(ctx, req)
	})
}

// PatternLabService/RunCommand calls the gRPC method.
func (c *Client) PatternLabServiceRunCommand(ctx context.Context, req *pb.RunCommandRequest) (*pb.RunCommandResponse, error) {
	return withRetry(ctx, c.opts.RetryAttempts, c.opts.RetryBackoff, func(ctx context.Context) (*pb.RunCommandResponse, error) {
		client := pb.NewPatternLabServiceClient(c.conn)
		return client.RunCommand(ctx, req)
	})
}

// PatternLabService/RunIterator calls the gRPC method.
func (c *Client) PatternLabServiceRunIterator(ctx context.Context, req *pb.RunIteratorRequest) (*pb.RunIteratorResponse, error) {
	return withRetry(ctx, c.opts.RetryAttempts, c.opts.RetryBackoff, func(ctx context.Context) (*pb.RunIteratorResponse, error) {
		client := pb.NewPatternLabServiceClient(c.conn)
		return client.RunIterator(ctx, req)
	})
}

// PatternLabService/RunMediator calls the gRPC method.
func (c *Client) PatternLabServiceRunMediator(ctx context.Context, req *pb.RunMediatorRequest) (*pb.RunMediatorResponse, error) {
	return withRetry(ctx, c.opts.RetryAttempts, c.opts.RetryBackoff, func(ctx context.Context) (*pb.RunMediatorResponse, error) {
		client := pb.NewPatternLabServiceClient(c.conn)
		return client.RunMediator(ctx, req)
	})
}

// PatternLabService/RunMemento calls the gRPC method.
func (c *Client) PatternLabServiceRunMemento(ctx context.Context, req *pb.RunMementoRequest) (*pb.RunMementoResponse, error) {
	return withRetry(ctx, c.opts.RetryAttempts, c.opts.RetryBackoff, func(ctx context.Context) (*pb.RunMementoResponse, error) {
		client := pb.NewPatternLabServiceClient(c.conn)
		return client.RunMemento(ctx, req)
	})
}

// PatternLabService/RunObserver calls the gRPC method.
func (c *Client) PatternLabServiceRunObserver(ctx context.Context, req *pb.RunObserverRequest) (*pb.RunObserverResponse, error) {
	return withRetry(ctx, c.opts.RetryAttempts, c.opts.RetryBackoff, func(ctx context.Context) (*pb.RunObserverResponse, error) {
		client := pb.NewPatternLabServiceClient(c.conn)
		return client.RunObserver(ctx, req)
	})
}

// PatternLabService/RunState calls the gRPC method.
func (c *Client) PatternLabServiceRunState(ctx context.Context, req *pb.RunStateRequest) (*pb.RunStateResponse, error) {
	return withRetry(ctx, c.opts.RetryAttempts, c.opts.RetryBackoff, func(ctx context.Context) (*pb.RunStateResponse, error) {
		client := pb.NewPatternLabServiceClient(c.conn)
		return client.RunState(ctx, req)
	})
}

// PatternLabService/RunStrategy calls the gRPC method.
func (c *Client) PatternLabServiceRunStrategy(ctx context.Context, req *pb.RunStrategyRequest) (*pb.RunStrategyResponse, error) {
	return withRetry(ctx, c.opts.RetryAttempts, c.opts.RetryBackoff, func(ctx context.Context) (*pb.RunStrategyResponse, error) {
		client := pb.NewPatternLabServiceClient(c.conn)
		return client.RunStrategy(ctx, req)
	})
}

// PatternLabService/RunTemplateMethod calls the gRPC method.
func (c *Client) PatternLabServiceRunTemplateMethod(ctx context.Context, req *pb.RunTemplateMethodRequest) (*pb.RunTemplateMethodResponse, error) {
	return withRetry(ctx, c.opts.RetryAttempts, c.opts.RetryBackoff, func(ctx context.Context) (*pb.RunTemplateMethodResponse, error) {
		client := pb.NewPatternLabServiceClient(c.conn)
		return client.RunTemplateMethod(ctx, req)
	})
}

// PatternLabService/RunVisitor calls the gRPC method.
func (c *Client) PatternLabServiceRunVisitor(ctx context.Context, req *pb.RunVisitorRequest) (*pb.RunVisitorResponse, error) {
	return withRetry(ctx, c.opts.RetryAttempts, c.opts.RetryBackoff, func(ctx context.Context) (*pb.RunVisitorResponse, error) {
		client := pb.NewPatternLabServiceClient(c.conn)
		return client.RunVisitor(ctx, req)
	})
}

func withRetry[T any](ctx context.Context, attempts int, backoff time.Duration, fn func(context.Context) (T, error)) (T, error) {
	var lastErr error
	var zero T
	for i := 0; i < attempts; i++ {
		response, err := fn(ctx)
		if err == nil {
			return response, nil
		}
		lastErr = err
		time.Sleep(backoff)
		backoff = backoff * 2
	}
	return zero, lastErr
}

func normalizeOptions(opts Options) Options {
	if opts.Timeout <= 0 {
		opts.Timeout = 3 * time.Second
	}
	if opts.RetryAttempts <= 0 {
		opts.RetryAttempts = 2
	}
	if opts.RetryBackoff <= 0 {
		opts.RetryBackoff = 200 * time.Millisecond
	}
	return opts
}

func clientUnaryTimeout(timeout time.Duration) grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		if timeout <= 0 {
			return invoker(ctx, method, req, reply, cc, opts...)
		}
		if _, ok := ctx.Deadline(); ok {
			return invoker(ctx, method, req, reply, cc, opts...)
		}
		ctx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()
		return invoker(ctx, method, req, reply, cc, opts...)
	}
}

func clientUnaryLogger() grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		start := time.Now()
		err := invoker(ctx, method, req, reply, cc, opts...)
		requestID := ""
		if md, ok := metadata.FromOutgoingContext(ctx); ok {
			if values := md.Get("x-request-id"); len(values) > 0 {
				requestID = values[0]
			}
		}
		logger.FromContext(ctx).Info("grpc client request",
			zap.String("grpc.method", method),
			zap.Int64("grpc.duration_ms", time.Since(start).Milliseconds()),
			zap.String("request_id", requestID),
			zap.Error(err),
		)
		return err
	}
}
