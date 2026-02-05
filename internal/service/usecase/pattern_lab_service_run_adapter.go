package usecase

import (
	"context"

	pb "github.com/agambondan/design-pattern/pkg"
)

func (u *PatternLabServiceUsecase) RunAdapter(ctx context.Context, req *pb.RunAdapterRequest) (*pb.RunAdapterResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	// TODO: implement business logic.
	resp := &pb.RunAdapterResponse{}
	if err := u.store.SaveCall(ctx, "PatternLabService", "RunAdapter", req, resp); err != nil {
		return nil, err
	}
	return resp, nil
}
