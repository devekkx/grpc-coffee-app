# Architecture

## Overview

```
┌──────────────┐     gRPC      ┌─────────────────────────────────┐
│  gRPC Client │ ◄──────────► │  gRPC Server (:50051)           │
└──────────────┘               │                                 │
                               │  ┌─────────────────────────┐   │
                               │  │  Middleware Chain        │   │
                               │  │  - Request ID           │   │
                               │  │  - Logging              │   │
                               │  │  - Recovery             │   │
                               │  │  - Rate Limiter         │   │
                               │  │  - Deadline             │   │
                               │  └──────────┬──────────────┘   │
                               │             │                   │
                               │  ┌──────────▼──────────────┐   │
                               │  │  CoffeeServer Handlers  │   │
                               │  └──────────┬──────────────┘   │
                               │             │                   │
                               │  ┌──────────▼──────────────┐   │
                               │  │  OrderStore / MenuStore  │   │
                               │  │  (In-memory, thread-safe)│   │
                               │  └─────────────────────────┘   │
                               └─────────────────────────────────┘
```

## Key Packages

| Package | Responsibility |
|---------|----------------|
| `internal/server` | gRPC handler implementations |
| `internal/store`  | Data access layer (order + menu) |
| `internal/middleware` | Interceptors (logging, rate limit, etc.) |
| `internal/config` | Environment-based configuration |
| `internal/metrics` | Atomic server metrics |
| `internal/errors`  | Typed errors and gRPC mapping |
| `internal/pagination` | Page token encoding/decoding |
