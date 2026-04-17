# dummy-notifications

Notification delivery service (Go/stdlib). Accepts notification requests, stores them in memory, returns a receipt.

## Run

```bash
go run main.go
```

## Test

```bash
go test ./...
```

Uses `net/http/httptest` — no running server needed.

## Conventions

- Stdlib `net/http` only, no frameworks.
- All shared state in `store/`. Handlers import store, not the reverse.
- Always set `Content-Type: application/json` before writing JSON.
- Handlers have signature `func(http.ResponseWriter, *http.Request)`.
