# go-backend

Go backend scaffold with normalized routing, versioned handlers, and a standard `cmd` + `internal` layout.

![Request flow](docs/images/request_flow.png)

## Structure

```text
cmd/api/
internal/app/
internal/config/
internal/http/handlers/v1/
internal/http/router/
internal/platform/
tests/
```

## Run

```powershell
go run ./cmd/api
```

## Test

```powershell
go test ./...
```

## Default routes

- `GET /health`
- `GET /api/v1/health`
