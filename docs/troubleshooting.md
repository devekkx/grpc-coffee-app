# Troubleshooting

## Connection Refused

**Symptom:** `rpc error: code = Unavailable desc = connection refused`

**Fix:** Ensure the server is running on the expected port.
```bash
make run-server
# or
GRPC_PORT=50051 go run ./cmd/server
```

## Proto Regeneration

If handlers fail to compile after proto changes, regenerate:
```bash
make proto
```

## Rate Limit Errors

**Symptom:** `rpc error: code = ResourceExhausted`

The default rate limiter allows 100 requests/minute per RPC method. Reduce request frequency or increase the limit in `cmd/server/main.go`.

## Panic Recovery

The recovery interceptor catches all panics and returns `codes.Internal`. Check server logs for the stack trace.
