package errors

import "fmt"

func WithContext(err *AppError, ctx string) *AppError {
	return &AppError{
		Code:    err.Code,
		Message: fmt.Sprintf("%s: %s", ctx, err.Message),
		Err:     err.Err,
	}
}

func Is(err error, target *AppError) bool {
	if appErr, ok := err.(*AppError); ok {
		return appErr.Code == target.Code && appErr.Message == target.Message
	}
	return false
}
