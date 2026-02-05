package usecase

import (
	"context"

	pb "github.com/agambondan/design-pattern/pkg"
)

func (u *PatternLabServiceUsecase) RunDecorator(ctx context.Context, req *pb.RunDecoratorRequest) (*pb.RunDecoratorResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	// TODO: implement business logic.
	resp := &pb.RunDecoratorResponse{}
	if err := u.store.SaveCall(ctx, "PatternLabService", "RunDecorator", req, resp); err != nil {
		return nil, err
	}
	return resp, nil
}
