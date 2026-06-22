package errors

import (
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestToGRPC_NotFound(t *testing.T) {
	err := ToGRPC(ErrOrderNotFound)
	s, _ := status.FromError(err)
	if s.Code() != codes.NotFound {
		t.Errorf("expected NotFound, got %s", s.Code())
	}
}

func TestToGRPC_InvalidArgument(t *testing.T) {
	err := ToGRPC(ErrInvalidOrder)
	s, _ := status.FromError(err)
	if s.Code() != codes.InvalidArgument {
		t.Errorf("expected InvalidArgument, got %s", s.Code())
	}
}
