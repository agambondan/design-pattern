package usecase

import (
	"context"

	pb "github.com/agambondan/design-pattern/pkg"
)

func (u *PatternLabServiceUsecase) RunTemplateMethod(ctx context.Context, req *pb.RunTemplateMethodRequest) (*pb.RunTemplateMethodResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	// TODO: implement business logic.
	resp := &pb.RunTemplateMethodResponse{}
	if err := u.store.SaveCall(ctx, "PatternLabService", "RunTemplateMethod", req, resp); err != nil {
		return nil, err
	}
	return resp, nil
}
