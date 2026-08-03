# Sentinel

Sentinel is a lightweight distributed monitoring platform built with Go, gRPC, PostgreSQL, Gin, and GORM.

The system consists of two independent applications:

- Agent – collects system-level and service-level metrics from Linux hosts and streams them to HQ using gRPC.
- HQ – receives metric streams from multiple agents, stores them in PostgreSQL, and exposes REST APIs for monitoring clients.

## Architecture

```mermaid
flowchart LR
    A[Agent] -- gRPC --> G[HQ gRPC Server]
    G --> R[Repository Layer]
    R --> P[(PostgreSQL)]

    API[REST API - Gin] --> R
    Client[Browser / Postman] --> API
```

## Technologies

- Go
- gRPC
- Protocol Buffers
- PostgreSQL
- GORM
- Gin Web Framework
- Docker & Docker Compose
- gopsutil

## Project Structure

```text
Sentinel/
├── agent/
│   ├── collector.go
│   └── main.go
├── hq/
│   ├── db/
│   ├── grpc_server.go
│   ├── main.go
│   └── rest_server.go
├── proto/
│   ├── sentinel.proto
│   ├── sentinel.pb.go
│   └── sentinel_grpc.pb.go
├── docs/
├── docker_compose.yml
├── go.mod
├── go.sum
└── README.md
```

## Features

### Agent

- Collect CPU usage
- Collect memory usage
- Collect disk usage
- Monitor configured services
- Stream metrics using gRPC
- Automatic reconnect to HQ

### HQ

- Accept multiple agent connections
- Store metrics in PostgreSQL
- REST API using Gin
- Repository pattern
- Docker support

## Installation

### Prerequisites

- Go 1.23 or newer
- PostgreSQL 15+
- Docker & Docker Compose (optional)
- Protobuf Compiler (`protoc`) only if modifying the proto definitions

### Generate Protobuf Files

```bash
protoc \
  --go_out=. \
  --go-grpc_out=. \
  proto/sentinel.proto
```

### Build Project

```bash
go build ./...
```

## Configuration

The project uses environment variables and local runtime defaults. The HQ service expects PostgreSQL to be reachable at the configured database URL.

### Agent

The agent currently connects to HQ at the default address `localhost:50051` from [agent/main.go](agent/main.go).

### HQ

The HQ service initializes the database and serves the REST API on port `8080` and gRPC on port `50051` from [hq/main.go](hq/main.go).

## Database

Sentinel stores three main entities:

### Servers

Stores registered monitoring agents.

- Server ID
- Hostname
- Last Seen
- Online Status

### System Metrics

Stores time-series host metrics.

- CPU usage
- Memory usage
- Disk usage
- Collection time

### Service Metrics

Stores monitored service information.

- Service name
- Running status
- CPU usage
- Memory usage
- Collection time

## REST API

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/health` | Health check |
| GET | `/servers` | List all registered servers |
| GET | `/servers/:id/stats` | Latest system statistics |
| GET | `/servers/:id/services` | Latest monitored services |

## Testing

Run all tests:

```bash
go test ./...
```

## Docker

Build and start the monitoring environment:

```bash
docker compose -f docker_compose.yml up --build
```

This starts:

- PostgreSQL
- HQ Server
- Agent

## Running Without Docker

### Run HQ

```bash
go run ./hq
```

### Run Agent

```bash
go run ./agent
```

## API Testing

Import the provided Postman collection from the [docs](docs) folder if available.

Example requests:

```bash
curl http://localhost:8080/servers
```

```bash
curl http://localhost:8080/servers/{id}/stats
```

```bash
curl http://localhost:8080/servers/{id}/services
```

## Future Improvements

- TLS / mTLS for gRPC communication
- JWT authentication
- Alerting system
- Real-time dashboard
- Metric retention policies
- Horizontal scaling
- Agent-side buffering during network failures

## Author

Isuru Adikari

Software Engineering Technical Assignment – Sentinel Distributed Monitoring System
