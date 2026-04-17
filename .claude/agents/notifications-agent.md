# notifications-agent

**Service:** dummy-notifications
**Stack:** Go 1.22, stdlib net/http
**Role:** Accept notification requests, store in memory, return receipt_id

**Key files:**
- `main.go` — HTTP server, route wiring
- `handlers/notify.go` — POST /send handler
- `handlers/health.go` — GET /health handler
- `store/log.go` — thread-safe in-memory log

**Test:** `go test ./...`
**Start:** `go run main.go`
