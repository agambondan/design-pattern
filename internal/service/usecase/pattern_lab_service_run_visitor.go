package usecase

import (
	"context"

	pb "github.com/agambondan/design-pattern/pkg"
)

func (u *PatternLabServiceUsecase) RunVisitor(ctx context.Context, req *pb.RunVisitorRequest) (*pb.RunVisitorResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	// TODO: implement business logic.
	resp := &pb.RunVisitorResponse{}
	if err := u.store.SaveCall(ctx, "PatternLabService", "RunVisitor", req, resp); err != nil {
		return nil, err
	}
	return resp, nil
}
