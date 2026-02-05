package grpcserver

import (
	"context"

	apperrors "github.com/agambondan/design-pattern/internal/common/errors"
	pb "github.com/agambondan/design-pattern/pkg"
)

func (s *PatternLabServiceHandler) RunMemento(ctx context.Context, req *pb.RunMementoRequest) (*pb.RunMementoResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, apperrors.ToStatus(err)
	}
	resp, err := s.usecase.RunMemento(ctx, req)
	if err != nil {
		return nil, apperrors.ToStatus(err)
	}
	return resp, nil
}
