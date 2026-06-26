# gRPC Coffee App

A gRPC-based coffee ordering service built with Go and Protocol Buffers.

## Services

| RPC | Type | Description |
|-----|------|-------------|
| `GetMenu` | Server streaming | Stream menu items, optionally filtered by category |
| `PlaceOrder` | Unary | Place an order and receive a receipt |
| `GetOrderStatus` | Unary | Check the status of a placed order |

## Getting Started

### Prerequisites
- Go 1.22+
- `protoc` with `protoc-gen-go` and `protoc-gen-go-grpc`

### Generate proto stubs
\`\`\`bash
make proto
\`\`\`

### Run the server
\`\`\`bash
make run-server
# or with Docker:
docker compose up
\`\`\`

### Run the client
\`\`\`bash
make run-client
\`\`\`

## Project Structure

\`\`\`
.
├── coffee_app.proto          # gRPC service & message definitions
├── cmd/
│   ├── server/main.go        # Server entry point
│   └── client/main.go        # Client example
├── internal/
│   ├── config/               # Environment-based configuration
│   ├── server/               # gRPC handler implementations
│   └── store/                # In-memory order store
└── .github/workflows/        # CI/CD pipelines
\`\`\`

## License

[MIT](LICENSE)

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). Please read the [Code of Conduct](CODE_OF_CONDUCT.md) before opening issues or PRs.
