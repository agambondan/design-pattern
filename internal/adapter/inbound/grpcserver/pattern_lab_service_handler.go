package grpcserver

import (
	port "github.com/agambondan/design-pattern/internal/port/pattern_lab_service"
	pb "github.com/agambondan/design-pattern/pkg"
)

// PatternLabServiceHandler wires gRPC calls to usecases.
type PatternLabServiceHandler struct {
	pb.UnimplementedPatternLabServiceServer
	usecase port.PatternLabServiceUsecase
}

// NewPatternLabServiceHandler builds a gRPC handler with usecase dependencies.
func NewPatternLabServiceHandler(usecase port.PatternLabServiceUsecase) *PatternLabServiceHandler {
	return &PatternLabServiceHandler{usecase: usecase}
}
