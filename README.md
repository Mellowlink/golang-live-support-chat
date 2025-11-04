# Live Support Chat

Real-time customer support chat system with WebSocket support built in Go.

## Features

- WebSocket-based real-time messaging
- Session management (Open → Active → Resolved → Closed)
- Customer-to-representative chat routing
- In-memory message storage
- Customer feedback collection

## Quick Start

### Prerequisites

- Go 1.21+

### Installation

```bash
go mod download
```

### Run Server

```bash
go run cmd/main.go
```

Server starts on `http://localhost:8080`

### Run Tests

```bash
# All tests
go test ./... -v

# With coverage
go test ./... -cover

# Specific package
go test ./internal/storage -v
```

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/ws?user_id={id}` | WebSocket connection |
| GET | `/api/v1/sessions/open` | List open sessions |
| POST | `/api/v1/sessions/close/{id}` | Close session |