package port

import (
	"context"

	pb "github.com/agambondan/design-pattern/pkg"
)

// PatternLabServiceUsecase defines inbound contract for PatternLabService.
type PatternLabServiceUsecase interface {
	RunAbstractFactory(ctx context.Context, req *pb.RunPatternRequest) (*pb.RunPatternResponse, error)
	RunBuilder(ctx context.Context, req *pb.RunPatternRequest) (*pb.RunPatternResponse, error)
	RunFactoryMethod(ctx context.Context, req *pb.RunPatternRequest) (*pb.RunPatternResponse, error)
	RunPrototype(ctx context.Context, req *pb.RunPatternRequest) (*pb.RunPatternResponse, error)
	RunSingleton(ctx context.Context, req *pb.RunPatternRequest) (*pb.RunPatternResponse, error)
	RunAdapter(ctx context.Context, req *pb.RunPatternRequest) (*pb.RunPatternResponse, error)
	RunBridge(ctx context.Context, req *pb.RunPatternRequest) (*pb.RunPatternResponse, error)
	RunComposite(ctx context.Context, req *pb.RunPatternRequest) (*pb.RunPatternResponse, error)
	RunDecorator(ctx context.Context, req *pb.RunPatternRequest) (*pb.RunPatternResponse, error)
	RunFacade(ctx context.Context, req *pb.RunPatternRequest) (*pb.RunPatternResponse, error)
	RunFlyweight(ctx context.Context, req *pb.RunPatternRequest) (*pb.RunPatternResponse, error)
	RunProxy(ctx context.Context, req *pb.RunPatternRequest) (*pb.RunPatternResponse, error)
	RunChainOfResponsibility(ctx context.Context, req *pb.RunPatternRequest) (*pb.RunPatternResponse, error)
	RunCommand(ctx context.Context, req *pb.RunPatternRequest) (*pb.RunPatternResponse, error)
	RunIterator(ctx context.Context, req *pb.RunPatternRequest) (*pb.RunPatternResponse, error)
	RunMediator(ctx context.Context, req *pb.RunPatternRequest) (*pb.RunPatternResponse, error)
	RunMemento(ctx context.Context, req *pb.RunPatternRequest) (*pb.RunPatternResponse, error)
	RunObserver(ctx context.Context, req *pb.RunPatternRequest) (*pb.RunPatternResponse, error)
	RunState(ctx context.Context, req *pb.RunPatternRequest) (*pb.RunPatternResponse, error)
	RunStrategy(ctx context.Context, req *pb.RunPatternRequest) (*pb.RunPatternResponse, error)
	RunTemplateMethod(ctx context.Context, req *pb.RunPatternRequest) (*pb.RunPatternResponse, error)
	RunVisitor(ctx context.Context, req *pb.RunPatternRequest) (*pb.RunPatternResponse, error)
}
