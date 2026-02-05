package grpcserver

import (
	port "github.com/agambondan/design-pattern/internal/port/pattern_lab_service"
	pb "github.com/agambondan/design-pattern/pkg"
	"google.golang.org/grpc"
)

// Deps groups gRPC server dependencies.
type Deps struct {
	PatternLabService port.PatternLabServiceUsecase
}

// Register registers gRPC services on the server.
func Register(server *grpc.Server, deps Deps) {
	if deps.PatternLabService != nil {
		pb.RegisterPatternLabServiceServer(server, NewPatternLabServiceHandler(deps.PatternLabService))
	}
}
