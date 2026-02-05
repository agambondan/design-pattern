package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"time"

	port "github.com/agambondan/design-pattern/internal/port/pattern_lab_service"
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
	Store    port.PatternResultStore
	Cache    port.CachePort
	Audit    port.AuditPort
	CacheTTL time.Duration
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
	return &PatternLabServiceUsecase{store: &resultStoreAdapter{deps: deps}}
}

var _ port.PatternLabServiceUsecase = (*PatternLabServiceUsecase)(nil)

type resultStoreAdapter struct {
	deps Deps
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
	patternName := strings.TrimPrefix(method, "Run")
	category := patternCategory(patternName)
	input := readInput(request)
	cacheKey := strings.ToLower(patternName) + ":" + input

	resultText := "executed " + patternName
	cacheUsed := "none"
	if a.deps.Cache != nil {
		if cached, found, err := a.deps.Cache.Get(ctx, cacheKey); err == nil && found {
			resultText = cached
			cacheUsed = a.deps.Cache.Name() + "(hit)"
		} else {
			cacheUsed = a.deps.Cache.Name() + "(miss)"
			_ = a.deps.Cache.Set(ctx, cacheKey, resultText, a.deps.CacheTTL)
		}
	}

	payload := &pb.PatternResponse{
		PatternName: patternName,
		Category:    category,
		Input:       input,
		Result:      resultText,
		TraceId:     newTraceID(),
		Timestamp:   time.Now().UTC().Format(time.RFC3339),
	}
	if a.deps.Store != nil {
		payload.StorageUsed = a.deps.Store.Name()
	} else {
		payload.StorageUsed = "noop"
	}
	payload.CacheUsed = cacheUsed

	setResponseData(response, payload)

	if a.deps.Store != nil {
		err := a.deps.Store.SaveResult(ctx, port.PatternResult{
			PatternName: payload.PatternName,
			Category:    payload.Category,
			Input:       payload.Input,
			Result:      payload.Result,
			TraceID:     payload.TraceId,
			StorageUsed: payload.StorageUsed,
			CacheUsed:   payload.CacheUsed,
			Timestamp:   time.Now().UTC(),
		})
		if err != nil {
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

func readInput(request any) string {
	if request == nil {
		return ""
	}
	v := reflect.ValueOf(request)
	if v.Kind() == reflect.Pointer && !v.IsNil() {
		v = v.Elem()
	}
	if v.Kind() == reflect.Struct {
		f := v.FieldByName("Input")
		if f.IsValid() && f.Kind() == reflect.String {
			return f.String()
		}
	}
	data, err := json.Marshal(request)
	if err != nil {
		return ""
	}
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		return ""
	}
	if s, ok := m["input"].(string); ok {
		return s
	}
	return ""
}

func setResponseData(response any, payload *pb.PatternResponse) {
	if response == nil {
		return
	}
	v := reflect.ValueOf(response)
	if v.Kind() != reflect.Pointer || v.IsNil() {
		return
	}
	v = v.Elem()
	if v.Kind() != reflect.Struct {
		return
	}
	field := v.FieldByName("Data")
	if !field.IsValid() || !field.CanSet() {
		return
	}
	if field.Type() == reflect.TypeOf(&pb.PatternResponse{}) {
		field.Set(reflect.ValueOf(payload))
	}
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
		return fmt.Sprintf("unknown:%s", pattern)
	}
}
