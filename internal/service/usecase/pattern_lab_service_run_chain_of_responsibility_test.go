package usecase

import (
	"context"
	"errors"
	"testing"

	mocks "github.com/agambondan/design-pattern/mocks"
	pb "github.com/agambondan/design-pattern/pkg"
	"github.com/stretchr/testify/mock"
)

func TestPatternLabServiceUsecase_RunChainOfResponsibility(t *testing.T) {
	tests := []struct {
		name    string
		saveErr error
		wantErr bool
	}{
		{name: "ok"},
		{name: "store error", saveErr: errors.New("store error"), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := mocks.NewStore(t)
			usecase := NewPatternLabServiceUsecase(store)
			req := &pb.RunChainOfResponsibilityRequest{}

			store.On("SaveCall", mock.Anything, "PatternLabService", "RunChainOfResponsibility", req, mock.Anything).
				Return(tt.saveErr).
				Once()

			resp, err := usecase.RunChainOfResponsibility(context.Background(), req)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if resp == nil {
				t.Fatal("expected response")
			}
		})
	}
}
