package usecase

import (
	"context"

	pb "github.com/agambondan/design-pattern/pkg"
)

func (u *PatternLabServiceUsecase) RunFactoryMethod(ctx context.Context, req *pb.RunFactoryMethodRequest) (*pb.RunFactoryMethodResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	// TODO: implement business logic.
	resp := &pb.RunFactoryMethodResponse{}
	if err := u.store.SaveCall(ctx, "PatternLabService", "RunFactoryMethod", req, resp); err != nil {
		return nil, err
	}
	return resp, nil
}
