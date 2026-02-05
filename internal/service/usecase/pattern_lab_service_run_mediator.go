package usecase

import (
	"context"

	pb "github.com/agambondan/design-pattern/pkg"
)

func (u *PatternLabServiceUsecase) RunMediator(ctx context.Context, req *pb.RunMediatorRequest) (*pb.RunMediatorResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	// TODO: implement business logic.
	resp := &pb.RunMediatorResponse{}
	if err := u.store.SaveCall(ctx, "PatternLabService", "RunMediator", req, resp); err != nil {
		return nil, err
	}
	return resp, nil
}
