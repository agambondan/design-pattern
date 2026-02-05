package usecase

import (
	"context"

	pb "github.com/agambondan/design-pattern/pkg"
)

func (u *PatternLabServiceUsecase) RunBuilder(ctx context.Context, req *pb.RunBuilderRequest) (*pb.RunBuilderResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	// TODO: implement business logic.
	resp := &pb.RunBuilderResponse{}
	if err := u.store.SaveCall(ctx, "PatternLabService", "RunBuilder", req, resp); err != nil {
		return nil, err
	}
	return resp, nil
}
