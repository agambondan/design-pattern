package grpcserver

import (
	"context"

	apperrors "github.com/agambondan/design-pattern/internal/common/errors"
	pb "github.com/agambondan/design-pattern/pkg"
)

func (s *PatternLabServiceHandler) RunFlyweight(ctx context.Context, req *pb.RunFlyweightRequest) (*pb.RunFlyweightResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, apperrors.ToStatus(err)
	}
	resp, err := s.usecase.RunFlyweight(ctx, req)
	if err != nil {
		return nil, apperrors.ToStatus(err)
	}
	return resp, nil
}
