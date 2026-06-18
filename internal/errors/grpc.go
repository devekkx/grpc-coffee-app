package errors

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func ToGRPC(err *AppError) error {
	var code codes.Code
	switch err.Code {
	case CodeNotFound:
		code = codes.NotFound
	case CodeInvalidInput:
		code = codes.InvalidArgument
	case CodeAlreadyExists:
		code = codes.AlreadyExists
	case CodeUnauthorized:
		code = codes.Unauthenticated
	default:
		code = codes.Internal
	}
	return status.Errorf(code, err.Message)
}
