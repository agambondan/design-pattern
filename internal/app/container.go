package app

import (
	"context"
	"errors"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	grpcin "github.com/agambondan/design-pattern/internal/adapter/inbound/grpcserver"
	httpin "github.com/agambondan/design-pattern/internal/adapter/inbound/httpfiber"
	"github.com/agambondan/design-pattern/internal/adapter/inbound/middleware"
	grpcclient "github.com/agambondan/design-pattern/internal/adapter/outbound/grpcclient"
	"github.com/agambondan/design-pattern/internal/adapters/outbound/cache/hybrid"
	inmemcache "github.com/agambondan/design-pattern/internal/adapters/outbound/cache/inmem"
	rediscache "github.com/agambondan/design-pattern/internal/adapters/outbound/cache/redis"
	"github.com/agambondan/design-pattern/internal/adapters/outbound/eventbus"
	"github.com/agambondan/design-pattern/internal/adapters/outbound/exchangerate"
	postgresgorm "github.com/agambondan/design-pattern/internal/adapters/outbound/postgresgorm"
	gormacc "github.com/agambondan/design-pattern/internal/adapters/outbound/postgresgorm/accounting"
	postgresnative "github.com/agambondan/design-pattern/internal/adapters/outbound/postgresnative"
	nativeacc "github.com/agambondan/design-pattern/internal/adapters/outbound/postgresnative/accounting"
	dualqueue "github.com/agambondan/design-pattern/internal/adapters/outbound/queue/dual"
	inmemqueue "github.com/agambondan/design-pattern/internal/adapters/outbound/queue/inmem"
	redisqueue "github.com/agambondan/design-pattern/internal/adapters/outbound/queue/redis"
	sqlaudit "github.com/agambondan/design-pattern/internal/adapters/outbound/sqlite"
	"github.com/agambondan/design-pattern/internal/common/config"
	"github.com/agambondan/design-pattern/internal/common/logger"
	"github.com/agambondan/design-pattern/internal/common/observability"
	port "github.com/agambondan/design-pattern/internal/port/pattern_lab_service"
	usecase "github.com/agambondan/design-pattern/internal/service/usecase"
	worker "github.com/agambondan/design-pattern/internal/worker/pattern_lab_service"
	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

type Container struct {
	Config config.Config
}

func NewContainer() (*Container, error) {
	cfg := config.Load()
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &Container{Config: cfg}, nil
}

type noopStore struct{}

func (noopStore) SaveResult(context.Context, port.PatternResult) error { return nil }
func (noopStore) Ping(context.Context) error                           { return nil }
func (noopStore) Close() error                                         { return nil }
func (noopStore) Name() string                                         { return "noop" }

type noopAudit struct{}

func (noopAudit) SaveCall(context.Context, string, string, any, any) error { return nil }
func (noopAudit) Ping(context.Context) error                               { return nil }
func (noopAudit) Close() error                                             { return nil }
func (noopAudit) Name() string                                             { return "noop" }

func buildStore(cfg config.Config) (port.PatternResultStore, func(), error) {
	switch cfg.DBMode {
	case "gorm":
		s, err := postgresgorm.New(cfg.PostgresDSN)
		if err != nil {
			return nil, nil, err
		}
		return s, func() { _ = s.Close() }, nil
	case "native":
		s, err := postgresnative.New(cfg.PostgresDSN)
		if err != nil {
			return nil, nil, err
		}
		return s, func() { _ = s.Close() }, nil
	default:
		return nil, nil, errors.New("unsupported db mode")
	}
}

func buildCache(cfg config.Config) (port.CachePort, func(), error) {
	inmem := inmemcache.New()
	switch cfg.CacheMode {
	case "inmem":
		return inmem, func() { _ = inmem.Close() }, nil
	case "redis":
		rc, err := rediscache.New(cfg.RedisAddr, cfg.RedisPass, cfg.RedisDB, cfg.RedisPrefix)
		if err != nil {
			return nil, nil, err
		}
		return rc, func() { _ = rc.Close() }, nil
	case "hybrid":
		rc, err := rediscache.New(cfg.RedisAddr, cfg.RedisPass, cfg.RedisDB, cfg.RedisPrefix)
		if err != nil {
			return inmem, func() { _ = inmem.Close() }, nil
		}
		h := hybrid.New(rc, inmem)
		return h, func() { _ = h.Close() }, nil
	default:
		return nil, nil, errors.New("unsupported cache mode")
	}
}

func buildQueue(cfg config.Config) (port.Queue, func(), error) {
	inmem := inmemqueue.New()
	switch cfg.QueueMode {
	case "inmem":
		return inmem, func() {}, nil
	case "redis":
		rq, err := redisqueue.New(cfg.RedisAddr, cfg.RedisPass, cfg.RedisDB)
		if err != nil {
			return nil, nil, err
		}
		return rq, func() {}, nil
	case "dual":
		rq, err := redisqueue.New(cfg.RedisAddr, cfg.RedisPass, cfg.RedisDB)
		if err != nil {
			return inmem, func() {}, nil
		}
		return dualqueue.New(rq, inmem), func() {}, nil
	default:
		return nil, nil, errors.New("unsupported queue mode")
	}
}

func buildAudit(cfg config.Config) (port.AuditPort, func(), error) {
	switch cfg.AuditMode {
	case "noop":
		n := noopAudit{}
		return n, func() {}, nil
	case "sqlite":
		a, err := sqlaudit.New(cfg.SQLiteDSN)
		if err != nil {
			return nil, nil, err
		}
		return a, func() { _ = a.Close() }, nil
	default:
		return nil, nil, errors.New("unsupported audit mode")
	}
}

func buildUsecase(cfg config.Config, queue port.Queue) (*usecase.PatternLabServiceUsecase, func(), error) {
	store, closeStore, err := buildStore(cfg)
	if err != nil {
		zap.L().Warn("store init failed, fallback noop", zap.Error(err))
		store = noopStore{}
		closeStore = func() {}
	}
	cache, closeCache, err := buildCache(cfg)
	if err != nil {
		zap.L().Warn("cache init failed, fallback inmem", zap.Error(err))
		fallback := inmemcache.New()
		cache = fallback
		closeCache = func() { _ = fallback.Close() }
	}
	audit, closeAudit, err := buildAudit(cfg)
	if err != nil {
		zap.L().Warn("audit init failed, fallback noop", zap.Error(err))
		audit = noopAudit{}
		closeAudit = func() {}
	}
	deps := usecase.Deps{
		Store:    store,
		Cache:    cache,
		Audit:    audit,
		Queue:    queue,
		EventBus: eventbus.New(),
		Exchange: exchangerate.New(),
		CacheTTL: 2 * time.Minute,
	}
	// attach accounting repositories if using postgres
	switch s := store.(type) {
	case *postgresnative.Store:
		repo := nativeacc.New(s.DB())
		if err := repo.Migrate(context.Background()); err != nil {
			zap.L().Warn("native accounting migrate failed; fallback memory engine", zap.Error(err))
		} else {
			deps.AccountRepo = repo
			deps.JournalRepo = repo
			deps.LedgerRepo = repo
			deps.PeriodRepo = repo
			deps.InvoiceRepo = repo
			deps.BillRepo = repo
			deps.PaymentRepo = repo
		}
	case *postgresgorm.Store:
		repo := gormacc.New(s.DB())
		if err := repo.Migrate(); err != nil {
			zap.L().Warn("gorm accounting migrate failed; fallback memory engine", zap.Error(err))
		} else {
			deps.AccountRepo = repo
			deps.JournalRepo = repo
			deps.LedgerRepo = repo
			deps.PeriodRepo = repo
			deps.InvoiceRepo = repo
			deps.BillRepo = repo
			deps.PaymentRepo = repo
		}
	}
	uc := usecase.NewPatternLabServiceUsecaseWithDeps(deps)
	cleanup := func() {
		closeAudit()
		closeCache()
		closeStore()
	}
	return uc, cleanup, nil
}

func RunAPI() {
	c, err := NewContainer()
	if err != nil {
		panic(err)
	}
	logShutdown, err := logger.Init(c.Config.LogLevel, c.Config.AppName, c.Config.AppVersion)
	if err != nil {
		panic(err)
	}
	defer logShutdown()
	obsShutdown := observability.Init(c.Config.ObservabilityEnabled())
	defer obsShutdown()

	queue, closeQueue, err := buildQueue(c.Config)
	if err != nil {
		zap.L().Warn("queue init failed, fallback inmem", zap.Error(err))
		queue = inmemqueue.New()
		closeQueue = func() {}
	}
	defer closeQueue()

	uc, closeDeps, err := buildUsecase(c.Config, queue)
	if err != nil {
		zap.L().Fatal("build usecase", zap.Error(err))
	}
	defer closeDeps()

	lis, err := net.Listen("tcp", c.Config.GRPCAddr)
	if err != nil {
		zap.L().Fatal("listen", zap.Error(err))
	}
	grpcSrv := grpc.NewServer(
		grpc.StatsHandler(observability.ServerStatsHandler()),
		grpc.ChainUnaryInterceptor(
			middleware.UnaryServerRequestIDInterceptor(),
			middleware.UnaryServerLoggerInterceptor(),
			middleware.UnaryServerAuthInterceptor(c.Config.AuthMode, c.Config.AuthAPIKey, c.Config.AuthJWTSecret, strings.Split(c.Config.AuthPublicMethods, ","), strings.Split(c.Config.AuthRequiredMethods, ",")),
			middleware.UnaryServerRateLimitInterceptor(c.Config.RateLimitRPS, c.Config.RateLimitBurst, c.Config.RateLimitKeyOrder),
			observability.UnaryServerMetricsInterceptor(),
		),
	)
	healthpb.RegisterHealthServer(grpcSrv, health.NewServer())
	grpcin.Register(grpcSrv, grpcin.Deps{PatternLabService: uc})

	app := fiber.New()
	middleware.RegisterMiddlewares(app, c.Config, zap.L())
	handler, err := httpin.New(c.Config.GRPCAddr, grpcclient.Options{
		Timeout:       c.Config.GRPCTimeout,
		RetryAttempts: c.Config.GRPCRetryAttempts,
		RetryBackoff:  c.Config.GRPCRetryBackoff,
	})
	if err != nil {
		zap.L().Fatal("grpc client", zap.Error(err))
	}
	defer handler.Close()
	RegisterRoutes(app, handler)

	errCh := make(chan error, 2)
	go func() { errCh <- grpcSrv.Serve(lis) }()
	go func() { errCh <- app.Listen(c.Config.GatewayAddr) }()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-errCh:
		if err != nil {
			zap.L().Error("server error", zap.Error(err))
		}
	case <-sigCh:
		zap.L().Info("shutdown signal")
	}
	grpcSrv.GracefulStop()
	_ = app.Shutdown()
}

func RunGRPC() {
	c, err := NewContainer()
	if err != nil {
		panic(err)
	}
	logShutdown, err := logger.Init(c.Config.LogLevel, c.Config.AppName, c.Config.AppVersion)
	if err != nil {
		panic(err)
	}
	defer logShutdown()
	obsShutdown := observability.Init(c.Config.ObservabilityEnabled())
	defer obsShutdown()

	queue, closeQueue, err := buildQueue(c.Config)
	if err != nil {
		zap.L().Warn("queue init failed, fallback inmem", zap.Error(err))
		queue = inmemqueue.New()
		closeQueue = func() {}
	}
	defer closeQueue()

	uc, closeDeps, err := buildUsecase(c.Config, queue)
	if err != nil {
		zap.L().Fatal("build usecase", zap.Error(err))
	}
	defer closeDeps()

	lis, err := net.Listen("tcp", c.Config.GRPCAddr)
	if err != nil {
		zap.L().Fatal("listen", zap.Error(err))
	}
	srv := grpc.NewServer()
	grpcin.Register(srv, grpcin.Deps{PatternLabService: uc})
	healthpb.RegisterHealthServer(srv, health.NewServer())

	errCh := make(chan error, 1)
	go func() { errCh <- srv.Serve(lis) }()
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	select {
	case <-sigCh:
	case <-errCh:
	}
	srv.GracefulStop()
}

func RunWorker() {
	c, err := NewContainer()
	if err != nil {
		panic(err)
	}
	logShutdown, err := logger.Init(c.Config.LogLevel, c.Config.AppName, c.Config.AppVersion)
	if err != nil {
		panic(err)
	}
	defer logShutdown()
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	queue, closeQueue, err := buildQueue(c.Config)
	if err != nil {
		zap.L().Warn("queue init failed, fallback inmem", zap.Error(err))
		queue = inmemqueue.New()
		closeQueue = func() {}
	}
	defer closeQueue()

	uc, closeDeps, err := buildUsecase(c.Config, queue)
	if err != nil {
		zap.L().Fatal("build usecase", zap.Error(err))
	}
	defer closeDeps()

	processor := worker.New(uc, queue)
	_ = processor.Process(ctx)
}
