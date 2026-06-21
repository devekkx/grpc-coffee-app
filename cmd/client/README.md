# Coffee App Client

A command-line gRPC client for the CoffeeApp service.

## Usage

```bash
# Run against local server
go run ./cmd/client

# Run against custom server
SERVER_ADDR=my-server:50051 go run ./cmd/client
```

## Environment Variables

| Variable      | Default           | Description          |
|---------------|-------------------|----------------------|
| `SERVER_ADDR` | `localhost:50051` | gRPC server address  |
