# Request Inspector

Request Inspector is a self-hosted developer tool for capturing, inspecting, and replaying HTTP requests. It provides temporary public endpoints that capture incoming requests, allowing developers to inspect headers, query parameters, request bodies, and metadata in real-time.

## Features

- **Dynamic Endpoint Creation**: Generate temporary public HTTP endpoints on demand
- **Real-Time Monitoring**: Live WebSocket updates when requests arrive
- **Request Inspection**: View complete request details including method, headers, query parameters, body, IP address, and timestamp
- **Request Replay**: Replay captured requests to any target URL with optional header and body modifications
- **Self-Hosted**: Full control over your data with Docker-based deployment

## Quick Start

### Prerequisites

- Docker and Docker Compose
- Ports 3000, 8080, and 5432 available

### Installation

1. Clone the repository:
```bash
git clone https://github.com/RajaeDev6/request-inspector.git
cd request-inspector
```

2. Start all services:
```bash
docker compose up --build
```

3. Access the application:
   - Web Interface: http://localhost:3000
   - API: http://localhost:8080

The database migrations will run automatically on first startup.

## Usage

### Creating an Endpoint

1. Open the web interface at http://localhost:3000
2. Click "Create Endpoint" to generate a new endpoint
3. Copy the generated endpoint URL (e.g., `http://localhost:3000/i/abc123def456`)

### Capturing Requests

Send any HTTP request to your endpoint:

```bash
# GET request
curl http://localhost:3000/i/abc123def456

# POST request with JSON
curl -X POST http://localhost:3000/i/abc123def456 \
  -H "Content-Type: application/json" \
  -d '{"key": "value"}'

# POST with query parameters
curl -X POST "http://localhost:3000/i/abc123def456?param1=value1&param2=value2" \
  -H "Authorization: Bearer token123"
```

### Inspecting Requests

Requests appear in real-time in the web dashboard. You can:
- View all captured requests in a table
- Click any request to see full details
- Inspect headers, body, query parameters, and metadata

### Replaying Requests

1. Click "View" on any captured request
2. Scroll to the "Replay Request" section
3. Enter a target URL
4. Optionally modify headers or body
5. Click "Replay Request" to send the request to the target
6. View the response from the target server

## API Reference

### Create Endpoint

```http
POST /api/endpoints
Content-Type: application/json
```

Response:
```json
{
  "id": "uuid",
  "endpoint_id": "abc123def456",
  "url": "/i/abc123def456",
  "created_at": "2024-01-01T00:00:00Z",
  "expires_at": null
}
```

### Get Requests

```http
GET /api/endpoints/{endpoint_id}/requests?limit=100
```

Response:
```json
{
  "requests": [
    {
      "id": "uuid",
      "endpoint_id": "abc123def456",
      "method": "POST",
      "headers": {"Content-Type": "application/json"},
      "body_base64": "eyJrZXkiOiJ2YWx1ZSJ9",
      "query_params": {"param1": "value1"},
      "remote_ip": "127.0.0.1",
      "created_at": "2024-01-01T00:00:00Z"
    }
  ],
  "count": 1
}
```

### Replay Request

```http
POST /api/replay/{request_id}
Content-Type: application/json

{
  "target_url": "https://example.com/api/endpoint",
  "headers": {
    "Content-Type": "application/json",
    "Authorization": "Bearer token"
  },
  "body": "{\"key\": \"value\"}"
}
```

Response:
```json
{
  "success": true,
  "status_code": 200,
  "headers": {"Content-Type": "application/json"},
  "body": "response body",
  "body_base64": "base64 encoded response"
}
```

### WebSocket

Connect to receive real-time updates:

```http
WS /ws/endpoints/{endpoint_id}
```

Messages:
```json
{
  "endpoint_id": "abc123def456",
  "type": "new_request",
  "data": {
    "id": "uuid",
    "method": "POST",
    "headers": {...},
    "body_base64": "...",
    "created_at": "2024-01-01T00:00:00Z"
  }
}
```

## Architecture

Request Inspector consists of:

- **Backend**: Go application using chi router, PostgreSQL database, and WebSocket support
- **Frontend**: React application with Vite build system
- **Database**: PostgreSQL for persistent storage

## Development

### Backend

```bash
cd backend
go mod download
go run cmd/server/main.go
```

Set environment variables:
```bash
export DATABASE_URL="postgres://postgres:postgres@localhost:5432/request_inspector?sslmode=disable"
export PORT=8080
```

### Frontend

```bash
cd frontend
npm install
npm run dev
```

## Configuration

Environment variables:

- `PORT`: Backend server port (default: 8080)
- `DATABASE_URL`: PostgreSQL connection string
- `MAX_BODY_SIZE`: Maximum request body size in bytes (default: 10MB)

## Safety Features

- Request size limits (configurable, default 10MB)
- Rate limiting (100 requests per minute per endpoint)
- Optional endpoint expiration

## License

MIT License. See LICENSE file for details.
