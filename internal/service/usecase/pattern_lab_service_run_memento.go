package usecase

import (
	"context"

	pb "github.com/agambondan/design-pattern/pkg"
)

func (u *PatternLabServiceUsecase) RunMemento(ctx context.Context, req *pb.RunMementoRequest) (*pb.RunMementoResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	// TODO: implement business logic.
	resp := &pb.RunMementoResponse{}
	if err := u.store.SaveCall(ctx, "PatternLabService", "RunMemento", req, resp); err != nil {
		return nil, err
	}
	return resp, nil
}
