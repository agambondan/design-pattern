package grpcserver

import (
	"context"

	apperrors "github.com/agambondan/design-pattern/internal/common/errors"
	pb "github.com/agambondan/design-pattern/pkg"
)

func (s *PatternLabServiceHandler) RunObserver(ctx context.Context, req *pb.RunObserverRequest) (*pb.RunObserverResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, apperrors.ToStatus(err)
	}
	resp, err := s.usecase.RunObserver(ctx, req)
	if err != nil {
		return nil, apperrors.ToStatus(err)
	}
	return resp, nil
}
