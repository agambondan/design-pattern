package usecase

import (
	"context"

	pb "github.com/agambondan/design-pattern/pkg"
)

func (u *PatternLabServiceUsecase) RunFacade(ctx context.Context, req *pb.RunFacadeRequest) (*pb.RunFacadeResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	// TODO: implement business logic.
	resp := &pb.RunFacadeResponse{}
	if err := u.store.SaveCall(ctx, "PatternLabService", "RunFacade", req, resp); err != nil {
		return nil, err
	}
	return resp, nil
}
