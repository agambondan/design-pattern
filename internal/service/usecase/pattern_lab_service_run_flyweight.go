package usecase

import (
	"context"

	pb "github.com/agambondan/design-pattern/pkg"
)

func (u *PatternLabServiceUsecase) RunFlyweight(ctx context.Context, req *pb.RunFlyweightRequest) (*pb.RunFlyweightResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	// TODO: implement business logic.
	resp := &pb.RunFlyweightResponse{}
	if err := u.store.SaveCall(ctx, "PatternLabService", "RunFlyweight", req, resp); err != nil {
		return nil, err
	}
	return resp, nil
}
