package usecase

import (
	"context"

	pb "github.com/agambondan/design-pattern/pkg"
)

func (u *PatternLabServiceUsecase) RunChainOfResponsibility(ctx context.Context, req *pb.RunPatternRequest) (*pb.RunPatternResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	// TODO: implement business logic.
	resp := &pb.RunPatternResponse{}
	if err := u.store.SaveCall(ctx, "PatternLabService", "RunChainOfResponsibility", req, resp); err != nil {
		return nil, err
	}
	return resp, nil
}
