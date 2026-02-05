package usecase

import (
	"context"

	pb "github.com/agambondan/design-pattern/pkg"
)

func (u *PatternLabServiceUsecase) RunObserver(ctx context.Context, req *pb.RunObserverRequest) (*pb.RunObserverResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	// TODO: implement business logic.
	resp := &pb.RunObserverResponse{}
	if err := u.store.SaveCall(ctx, "PatternLabService", "RunObserver", req, resp); err != nil {
		return nil, err
	}
	return resp, nil
}
