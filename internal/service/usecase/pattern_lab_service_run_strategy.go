package usecase

import (
	"context"

	pb "github.com/agambondan/design-pattern/pkg"
)

func (u *PatternLabServiceUsecase) RunStrategy(ctx context.Context, req *pb.RunStrategyRequest) (*pb.RunStrategyResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	// TODO: implement business logic.
	resp := &pb.RunStrategyResponse{}
	if err := u.store.SaveCall(ctx, "PatternLabService", "RunStrategy", req, resp); err != nil {
		return nil, err
	}
	return resp, nil
}
