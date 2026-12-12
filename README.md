# MyFitnessGoals Backend

REST API for the MyFitnessGoals fitness training platform.

## Prerequisites

- Go 1.24+
- PostgreSQL 12+
- Redis

## Setup

```bash
cd myfitnessgoals-api
go mod download
```

## Development

```bash
# Build
go build ./cmd/api

# Test
go test ./...

# Run
./main
```

## Configuration

Environment variables are required for database, Redis, Stripe, and Firebase connections. See `myfitnessgoals-api/.env.example` for details.

## Releasing

See [RELEASING.md](RELEASING.md) for how to cut a release: the `dev → main` PR, the merge, the version tag and hotfixes.

## MCP Server

This project includes an MCP (Model Context Protocol) server that allows AI assistants to interact with the API. See [mcp/README.md](mcp/README.md) for setup and usage instructions.

## Architecture

Clean Architecture with Domain, Application, and Infrastructure layers. See `.steering/ARCHITECTURE.md` for guidelines.

## License

MIT. See [LICENSE](LICENSE).
