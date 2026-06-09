# dome-server

Go microservice with HTTP REST and gRPC dual-protocol support for service heartbeat monitoring, registration, and health tracking.

## Prerequisites

- Go 1.25+
- protoc (protobuf compiler)
- protoc-gen-go, protoc-gen-go-grpc plugins
- Make

```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

## Quick Start

```bash
# Generate protobuf code (only needed after proto changes)
make proto

# Build and run
make run
```

The server starts HTTP on `:8080` and gRPC on `:50051` by default.

## Project Structure

```
dome-server/
├── cmd/main/                  # Application entry point
├── internal/
│   ├── config/                # Viper-based configuration loading
│   ├── db/                    # GORM database initialization
│   └── logger/                # Logrus logger setup
├── pkg/
│   ├── api/                   # Unified HTTP response types
│   ├── domain/                # Domain models and repository interfaces
│   ├── proto/                 # Protobuf definitions and generated code
│   ├── grpc/                  # gRPC server, client, and service handler
│   ├── http/                  # Gin HTTP server and handlers
│   └── service/               # Business logic and repository implementations
└── resources/                 # Configuration files
```

## Configuration

Edit `resources/application.properties` or use environment variables with the `DOME_` prefix.

| Config Key | Env Var | Default | Description |
|---|---|---|---|
| `http.port` | `DOME_HTTP_PORT` | `8080` | HTTP server port |
| `grpc.port` | `DOME_GRPC_PORT` | `50051` | gRPC server port |
| `db.type` | `DOME_DB_TYPE` | `sqlite` | Database type: `sqlite`, `mysql`, `tidb` |
| `db.path` | `DOME_DB_PATH` | `./data/app.db` | SQLite database file path |
| `db.host` | `DOME_DB_HOST` | `localhost` | MySQL/TiDB host |
| `db.port` | `DOME_DB_PORT` | `3306` | MySQL/TiDB port |
| `db.user` | `DOME_DB_USER` | `root` | MySQL/TiDB user |
| `db.password` | `DOME_DB_PASSWORD` | `password` | MySQL/TiDB password |
| `db.name` | `DOME_DB_NAME` | `demo_db` | MySQL/TiDB database name |
| `log.level` | `DOME_LOG_LEVEL` | `info` | Log level: `debug`, `info`, `warn`, `error` |
| `log.format` | `DOME_LOG_FORMAT` | `json` | Log format: `json`, `text` |
| `heartbeat.timeout` | `DOME_HEARTBEAT_TIMEOUT` | `5m` | Inactive node threshold |

### Switch to MySQL/TiDB

```bash
DOME_DB_TYPE=mysql DOME_DB_HOST=10.0.0.1 DOME_DB_NAME=dome ./bin/dome-server
```

## HTTP API

### Health Check

```bash
curl http://localhost:8080/api/v1/health
```

### Report Heartbeat

```bash
curl -X POST http://localhost:8080/api/v1/heartbeat \
  -H "Content-Type: application/json" \
  -d '{
    "service_id": "svc-001",
    "node_id": "node-001",
    "status": "healthy",
    "message": "all systems normal",
    "metadata": {"env": "prod", "region": "us-east"}
  }'
```

### List Services

```bash
curl http://localhost:8080/api/v1/services
```

### Get Service Status

```bash
curl http://localhost:8080/api/v1/services/svc-001
```

### Get Latest Heartbeat

```bash
curl http://localhost:8080/api/v1/heartbeat/svc-001/latest
```

### Get Heartbeat History

```bash
curl http://localhost:8080/api/v1/heartbeat/svc-001/history?limit=10
```

## gRPC API

Requires [grpcurl](https://github.com/fullstorydev/grpcurl) or a gRPC client.

### List Services (reflection)

```bash
grpcurl -plaintext localhost:50051 list
```

### Send Heartbeat

```bash
grpcurl -plaintext -d '{
  "service_id": "svc-001",
  "node_id": "node-001",
  "status": "healthy",
  "message": "ok"
}' localhost:50051 heartbeat.HeartbeatService/SendHeartbeat
```

### Get Service Status

```bash
grpcurl -plaintext -d '{"service_id": "svc-001"}' \
  localhost:50051 heartbeat.HeartbeatService/GetServiceStatus
```

### Stream Heartbeat

```bash
grpcurl -plaintext -d '{
  "service_id": "svc-001",
  "node_id": "node-001",
  "status": "healthy"
}' localhost:50051 heartbeat.HeartbeatService/StreamHeartbeat
```

## Makefile Commands

| Command | Description |
|---|---|
| `make proto` | Generate protobuf Go code |
| `make build` | Compile binary to `bin/dome-server` |
| `make run` | Build and run the server |
| `make test` | Run all tests |
| `make clean` | Remove binary and database files |

## Architecture

- **HTTP layer** (`pkg/http/`) — Gin handlers with request logging middleware
- **gRPC layer** (`pkg/grpc/`) — Server with unary/stream logging interceptors, reflection enabled; client with periodic heartbeat send loop
- **Service layer** (`pkg/service/`) — Heartbeat processing, node registration/updates, background cleanup of inactive nodes (>5 min no heartbeat)
- **Data layer** (`pkg/service/repository.go`) — GORM implementations of repository interfaces; supports SQLite (WAL mode) and MySQL/TiDB via upsert
- **Domain** (`pkg/domain/`) — `HeartbeatRecord` and `ServiceNode` models with a custom `JSON` type for GORM serialization; repository interfaces for dependency injection

## Graceful Shutdown

Sends `SIGINT` or `SIGTERM` to trigger graceful shutdown:

1. Stops the background cleanup routine
2. Shuts down HTTP server (30s drain timeout)
3. Gracefully stops gRPC server
4. Closes database connection
