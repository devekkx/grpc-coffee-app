package errors

const (
	CodeNotFound       = 404
	CodeInvalidInput   = 400
	CodeInternal       = 500
	CodeUnavailable    = 503
	CodeAlreadyExists  = 409
	CodeUnauthorized   = 401
)

var (
	ErrOrderNotFound    = New(CodeNotFound, "order not found")
	ErrItemNotFound     = New(CodeNotFound, "menu item not found")
	ErrInvalidOrder     = New(CodeInvalidInput, "invalid order")
	ErrOrderCancelled   = New(CodeInvalidInput, "order already cancelled")
)
