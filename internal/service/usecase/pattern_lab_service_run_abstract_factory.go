package usecase

import (
	"context"

	pb "github.com/agambondan/design-pattern/pkg"
)

func (u *PatternLabServiceUsecase) RunAbstractFactory(ctx context.Context, req *pb.RunAbstractFactoryRequest) (*pb.RunAbstractFactoryResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	// TODO: implement business logic.
	resp := &pb.RunAbstractFactoryResponse{}
	if err := u.store.SaveCall(ctx, "PatternLabService", "RunAbstractFactory", req, resp); err != nil {
		return nil, err
	}
	return resp, nil
}
