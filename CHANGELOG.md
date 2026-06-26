# Changelog

All notable changes to this project will be documented in this file.

## [Unreleased]

### Added
- gRPC CoffeeApp service with GetMenu, PlaceOrder, GetOrderStatus, CancelOrder, and ListOrders RPCs
- In-memory order and menu stores
- Pagination support for ListOrders and GetMenu
- Middleware: logging, request ID, recovery, rate limiting, metadata, deadline propagation
- Docker and Kubernetes deployment support
- GitHub Actions CI/CD pipelines

## [v0.1.0] - 2026-06-26

### Added
- Initial proto definition for CoffeeApp service
- Go gRPC server and client implementations
- Unit and benchmark tests
