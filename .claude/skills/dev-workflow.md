# dev-workflow

```bash
go run main.go

# Health check
curl http://localhost:3002/health

# Send notification
curl -X POST http://localhost:3002/send \
  -H "Content-Type: application/json" \
  -d '{"user_id":"u1","message":"hello"}'
```
