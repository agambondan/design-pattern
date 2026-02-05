package usecase

import (
	"context"

	pb "github.com/agambondan/design-pattern/pkg"
)

func (u *PatternLabServiceUsecase) RunIterator(ctx context.Context, req *pb.RunIteratorRequest) (*pb.RunIteratorResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	// TODO: implement business logic.
	resp := &pb.RunIteratorResponse{}
	if err := u.store.SaveCall(ctx, "PatternLabService", "RunIterator", req, resp); err != nil {
		return nil, err
	}
	return resp, nil
}
