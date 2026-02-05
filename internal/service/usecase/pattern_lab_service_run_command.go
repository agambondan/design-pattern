package usecase

import (
	"context"

	pb "github.com/agambondan/design-pattern/pkg"
)

func (u *PatternLabServiceUsecase) RunCommand(ctx context.Context, req *pb.RunCommandRequest) (*pb.RunCommandResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	// TODO: implement business logic.
	resp := &pb.RunCommandResponse{}
	if err := u.store.SaveCall(ctx, "PatternLabService", "RunCommand", req, resp); err != nil {
		return nil, err
	}
	return resp, nil
}
