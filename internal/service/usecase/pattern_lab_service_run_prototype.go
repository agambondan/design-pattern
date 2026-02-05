package usecase

import (
	"context"

	pb "github.com/agambondan/design-pattern/pkg"
)

func (u *PatternLabServiceUsecase) RunPrototype(ctx context.Context, req *pb.RunPrototypeRequest) (*pb.RunPrototypeResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	// TODO: implement business logic.
	resp := &pb.RunPrototypeResponse{}
	if err := u.store.SaveCall(ctx, "PatternLabService", "RunPrototype", req, resp); err != nil {
		return nil, err
	}
	return resp, nil
}
