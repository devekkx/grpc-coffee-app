package middleware

import "context"

type key string

const (
	KeyTraceID   key = "trace-id"
	KeyUserID    key = "user-id"
	KeyTenantID  key = "tenant-id"
)

func WithTraceID(ctx context.Context, traceID string) context.Context {
	return context.WithValue(ctx, KeyTraceID, traceID)
}

func TraceIDFrom(ctx context.Context) (string, bool) {
	v, ok := ctx.Value(KeyTraceID).(string)
	return v, ok
}
