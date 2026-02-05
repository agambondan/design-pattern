package port

import (
	"context"
	pb "github.com/agambondan/design-pattern/pkg"
)

// PatternLabServiceUsecase defines inbound contract for PatternLabService.
type PatternLabServiceUsecase interface {
	RunAbstractFactory(ctx context.Context, req *pb.RunAbstractFactoryRequest) (*pb.RunAbstractFactoryResponse, error)
	RunBuilder(ctx context.Context, req *pb.RunBuilderRequest) (*pb.RunBuilderResponse, error)
	RunFactoryMethod(ctx context.Context, req *pb.RunFactoryMethodRequest) (*pb.RunFactoryMethodResponse, error)
	RunPrototype(ctx context.Context, req *pb.RunPrototypeRequest) (*pb.RunPrototypeResponse, error)
	RunSingleton(ctx context.Context, req *pb.RunSingletonRequest) (*pb.RunSingletonResponse, error)
	RunAdapter(ctx context.Context, req *pb.RunAdapterRequest) (*pb.RunAdapterResponse, error)
	RunBridge(ctx context.Context, req *pb.RunBridgeRequest) (*pb.RunBridgeResponse, error)
	RunComposite(ctx context.Context, req *pb.RunCompositeRequest) (*pb.RunCompositeResponse, error)
	RunDecorator(ctx context.Context, req *pb.RunDecoratorRequest) (*pb.RunDecoratorResponse, error)
	RunFacade(ctx context.Context, req *pb.RunFacadeRequest) (*pb.RunFacadeResponse, error)
	RunFlyweight(ctx context.Context, req *pb.RunFlyweightRequest) (*pb.RunFlyweightResponse, error)
	RunProxy(ctx context.Context, req *pb.RunProxyRequest) (*pb.RunProxyResponse, error)
	RunChainOfResponsibility(ctx context.Context, req *pb.RunChainOfResponsibilityRequest) (*pb.RunChainOfResponsibilityResponse, error)
	RunCommand(ctx context.Context, req *pb.RunCommandRequest) (*pb.RunCommandResponse, error)
	RunIterator(ctx context.Context, req *pb.RunIteratorRequest) (*pb.RunIteratorResponse, error)
	RunMediator(ctx context.Context, req *pb.RunMediatorRequest) (*pb.RunMediatorResponse, error)
	RunMemento(ctx context.Context, req *pb.RunMementoRequest) (*pb.RunMementoResponse, error)
	RunObserver(ctx context.Context, req *pb.RunObserverRequest) (*pb.RunObserverResponse, error)
	RunState(ctx context.Context, req *pb.RunStateRequest) (*pb.RunStateResponse, error)
	RunStrategy(ctx context.Context, req *pb.RunStrategyRequest) (*pb.RunStrategyResponse, error)
	RunTemplateMethod(ctx context.Context, req *pb.RunTemplateMethodRequest) (*pb.RunTemplateMethodResponse, error)
	RunVisitor(ctx context.Context, req *pb.RunVisitorRequest) (*pb.RunVisitorResponse, error)
}
