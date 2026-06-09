# dome-server

Go microservice for service heartbeat monitoring with HTTP REST (Gin) and gRPC dual-protocol support.

## Build & Run

```bash
make build          # compile to bin/dome-server
make run            # build + run
make proto          # regenerate protobuf (after .proto changes)
go test -v ./...    # run tests
```

Requires Go 1.25+. Dependencies managed with Go modules (no vendor).

## Architecture

- `cmd/main/main.go` — entry point; wires config, logger, db, services, HTTP/gRPC servers, graceful shutdown
- `internal/config/` — Viper config from `resources/application.properties`, env var override with `DOME_` prefix
- `internal/db/` — GORM init with SQLite (default) or MySQL/TiDB; auto-migration
- `internal/logger/` — Logrus logger (JSON/text, configurable level)
- `pkg/domain/` — models (`HeartbeatRecord`, `ServiceNode`, custom `JSON` type) and repository interfaces
- `pkg/service/` — business logic (heartbeat processing, node management, inactive cleanup) + GORM repository implementations
- `pkg/grpc/` — gRPC server (interceptors, reflection), service handler, periodic heartbeat client
- `pkg/http/` — Gin server with logging middleware, route handlers
- `pkg/api/` — unified response envelope (`SuccessResponse`/`ErrorResponse`)
- `pkg/proto/` — `.proto` definitions, generated code in `gen/`

## Key Patterns

- **Dependency injection**: service layer depends on `domain.HeartbeatRepository` / `domain.ServiceNodeRepository` interfaces, not concrete types. Repositories receive `*gorm.DB` via constructors.
- **gRPC handler interfaces**: `pkg/grpc/service.go` defines `HeartbeatProcessor` and `NodeRegistrar` interfaces to avoid import cycles with the `service` package.
- **Custom JSON type**: `pkg/domain/models.go` implements `driver.Valuer`, `sql.Scanner`, `json.Marshaler`, `json.Unmarshaler` for `JSON map[string]interface{}` — stored as text in the database.
- **Upsert**: `gormServiceNodeRepository` uses GORM's `clause.OnConflict` on the `name` column for insert-or-update.

## Protobuf

Proto source: `pkg/proto/heartbeat.proto`. Generated code in `pkg/proto/gen/`. Regenerate with `make proto` (requires `protoc-gen-go` and `protoc-gen-go-grpc` on PATH).

## Configuration

Config file: `resources/application.properties`. Environment override prefix: `DOME_` (e.g. `DOME_HTTP_PORT=9090`). See README.md for full config table.

## Default Ports

- HTTP: 8080
- gRPC: 50051
