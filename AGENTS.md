# Mile Tree Service Agent Notes

## Project Overview

This is a Go service using Gin for HTTP routing and PostgreSQL for persistence.
The application entrypoint is `api/cmd/server/main.go`. Runtime wiring lives in
`api/internal/server`, routes in `api/internal/router`, handlers in
`api/internal/handler`, and database access in `api/internal/adapter` and
`api/internal/repository`.

The Go module path is:

```text
github.com/kritpi/mile-tree-service
```

## Local Setup

Install dependencies:

```bash
go mod download
```

Create a local env file when needed:

```bash
cp .env.example .env
```

Start PostgreSQL:

```bash
docker compose up -d postgres
```

Run the API:

```bash
go run ./api/cmd/server
```

The default server URL is `http://localhost:8080`.

## Useful Commands

Run tests:

```bash
go test ./...
```

Regenerate Swagger docs:

```bash
swag init -g api/cmd/server/main.go --parseInternal -o api/docs
```

Install the Swagger generator if `swag` is missing:

```bash
go install github.com/swaggo/swag/cmd/swag@latest
export PATH="$(go env GOPATH)/bin:$PATH"
```

## API And Swagger

API routes are grouped under `/api/v1`.

Current test endpoint:

```text
GET /api/v1/test/
```

Swagger UI:

```text
http://localhost:8080/docs/api
```

When adding or changing endpoints, update Swaggo annotations near the handler
and regenerate `api/docs`.

## Development Notes

- Keep generated Swagger files in `api/docs` in sync with handler annotations.
- Prefer small, package-local changes that match the existing `handler`,
  `service`, `repository`, and `adapter` boundaries.
- Do not assume PostgreSQL is running before tests; start it with Docker Compose
  if integration behavior is being verified.
- The service loads `.env` automatically via `godotenv`, then reads environment
  variables with `envconfig`.
