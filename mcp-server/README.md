# MyFitnessGoals MCP Server

A Model Context Protocol (MCP) server that provides access to the MyFitnessGoals Backend API. This enables Claude Code to discover and query backend API endpoints.

## Features

- **`call_api` tool**: Make any HTTP request to the MyFitnessGoals API
- **`list://endpoints` resource**: Discover all available API endpoints with documentation

## Installation

### Option 1: Download Pre-built Binary (Recommended)

Download the latest release for your platform from [GitHub Releases](https://github.com/your-org/myfitnessgoals-backend/releases):

| Platform | File |
|----------|------|
| macOS (Apple Silicon) | `mcp-server-darwin-arm64` |
| Windows | `mcp-server-windows-amd64.exe` |

After downloading, make it executable:

```bash
chmod +x mcp-server-darwin-arm64
mv mcp-server-darwin-arm64 ~/bin/mcp-server  # or wherever you prefer
```

### Option 2: Build from Source

Requires Go 1.24+:

```bash
cd mcp-server
go build -o mcp-server
```

## Configuration

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `API_BASE_URL` | Backend API URL | `http://localhost:8080` |
| `AUTH_TOKEN` | Optional pre-configured Bearer token | (none) |

### Claude Code Configuration

Add the MCP server to your `~/.claude/settings.json`:

```json
{
  "mcpServers": {
    "myfitnessgoals": {
      "command": "/path/to/mcp-server",
      "env": {
        "API_BASE_URL": "https://api.example.com/"
      }
    }
  }
}
```

Replace `/path/to/mcp-server` with the actual path where you saved the binary.

## Usage

After configuring Claude Code, restart it and you can interact with the API:

### Discover Endpoints

```
"What API endpoints are available?"
```

Claude will read the `list://endpoints` resource and show you all available endpoints organized by domain.

### Make API Calls

```
"Get my workouts"
```

Claude will use the `call_api` tool:

```json
{
  "method": "GET",
  "path": "/api/v1/workouts"
}
```

### Create Resources

```
"Create a workout called Leg Day"
```

Claude will use the `call_api` tool:

```json
{
  "method": "POST",
  "path": "/api/v1/workouts/create",
  "body": {
    "title": "Leg Day"
  }
}
```

### With Query Parameters

```
"Get the first 10 workouts for user abc123"
```

```json
{
  "method": "GET",
  "path": "/api/v1/workouts",
  "query": {
    "page": "1",
    "page_size": "10",
    "user_id": "abc123"
  }
}
```

## Tool Reference

### `call_api`

Makes HTTP requests to the MyFitnessGoals API.

**Parameters:**

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `method` | string | No | HTTP method (GET, POST, PUT, PATCH, DELETE). Default: GET |
| `path` | string | Yes | API path (e.g., `/api/v1/workouts`) |
| `body` | object | No | Request body for POST/PUT/PATCH |
| `headers` | object | No | Additional headers |
| `query` | object | No | Query parameters |

**Response:**

```json
{
  "status_code": 200,
  "headers": {...},
  "body": "..."
}
```

### `list://endpoints` Resource

Returns a JSON document with all available API endpoints, organized by domain.

## Architecture

```
┌─────────────────────────────────────┐
│         Claude Code                  │
│              │ stdio                 │
│              ▼                       │
│     ┌────────────────┐               │
│     │  MCP Server    │               │
│     │                │               │
│     │  Tools:        │               │
│     │  - call_api    │               │
│     │                │               │
│     │  Resources:    │               │
│     │  - endpoints   │               │
│     └────────┬───────┘               │
│              │ HTTP                  │
│              ▼                       │
│     ┌────────────────┐               │
│     │  Backend API   │               │
│     │  :8080         │               │
│     └────────────────┘               │
└─────────────────────────────────────┘
```

## Maintenance

Zero maintenance required. The `call_api` tool works with any endpoint - even new ones that don't exist yet.

If you want to update the endpoint discoverability list (optional), edit the `getEndpoints()` function in `main.go`.

## Development

### Build

```bash
go build -o mcp-server
```

### Test Locally

```bash
# Run the server
./mcp-server

# In another terminal, test via stdin
echo '{"jsonrpc":"2.0","id":1,"method":"tools/list"}' | ./mcp-server
```

## License

MIT
