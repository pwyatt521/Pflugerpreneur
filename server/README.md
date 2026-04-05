# Pflugerpreneur Server

Go-based REST API backend using protocol buffers.

## Quick Start

```bash
# Run the server
make server

# Or directly
cd server && go run ./cmd/server
```

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `SERVER_PORT` | 8080 | HTTP server port |
| `DB_HOST` | localhost | PostgreSQL host |
| `DB_PORT` | 5432 | PostgreSQL port |
| `DB_USER` | postgres | Database user |
| `DB_PASSWORD` | (empty) | Database password |
| `DB_NAME` | pflugerpreneur | Database name |
| `DB_SSLMODE` | disable | SSL mode |

## Project Structure

```
server/
├── api/proto/              # Protocol buffer definitions
├── cmd/server/main.go      # Entry point
├── internal/
│   ├── api/handler/        # HTTP handlers
│   ├── api/middleware/     # Auth, logging, recovery
│   ├── platform/config/    # Config loading
│   ├── platform/database/ # PostgreSQL connection
│   ├── repository/         # Data layer
│   └── service/           # Business logic
├── deployments/            # K8s manifests
└── Makefile               # Build shortcuts
```

## Makefile Targets

- `make run` - Build and run server
- `make build` - Build binary to `bin/server`
- `make tidy` - Update dependencies
- `make test` - Run tests
- `make proto` - Generate Go code from .proto files