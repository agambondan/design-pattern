package usecase

import (
	"context"

	pb "github.com/agambondan/design-pattern/pkg"
)

func (u *PatternLabServiceUsecase) RunComposite(ctx context.Context, req *pb.RunCompositeRequest) (*pb.RunCompositeResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	// TODO: implement business logic.
	resp := &pb.RunCompositeResponse{}
	if err := u.store.SaveCall(ctx, "PatternLabService", "RunComposite", req, resp); err != nil {
		return nil, err
	}
	return resp, nil
}
