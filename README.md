# gRPC Coffee App

A gRPC-based coffee ordering service built with Go and Protocol Buffers.

## Services

| RPC | Type | Description |
|-----|------|-------------|
| `GetMenu` | Server streaming | Stream menu items, optionally filtered by category |
| `PlaceOrder` | Unary | Place an order and receive a receipt |
| `GetOrderStatus` | Unary | Check the status of a placed order |
