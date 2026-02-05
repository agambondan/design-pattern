package usecase

import (
	"context"

	pb "github.com/agambondan/design-pattern/pkg"
)

func (u *PatternLabServiceUsecase) RunState(ctx context.Context, req *pb.RunStateRequest) (*pb.RunStateResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	// TODO: implement business logic.
	resp := &pb.RunStateResponse{}
	if err := u.store.SaveCall(ctx, "PatternLabService", "RunState", req, resp); err != nil {
		return nil, err
	}
	return resp, nil
}
