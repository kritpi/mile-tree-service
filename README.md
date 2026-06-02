# Mile Tree Service

Mile Tree Service is a Go HTTP API built with Gin. The service reads
configuration from environment variables, connects to PostgreSQL, and exposes
versioned API routes under `/api/v1`.

## Requirements

- Go 1.25 or newer
- Docker and Docker Compose
- `swag` CLI for regenerating Swagger docs

## Install

Install Go dependencies:

```bash
go mod download
```

Install the Swagger generator:

```bash
go install github.com/swaggo/swag/cmd/swag@latest
```

Make sure your Go binary directory is on `PATH`:

```bash
export PATH="$(go env GOPATH)/bin:$PATH"
```

## Configuration

The application loads `.env` automatically when it exists. Start from the
example file:

```bash
cp .env.example .env
```

Available environment variables:

| Name | Default | Description |
| --- | --- | --- |
| `POSTGRES_HOST` | `localhost` | PostgreSQL host |
| `POSTGRES_PORT` | `5432` | PostgreSQL port |
| `POSTGRES_DB` | `mile_tree` | PostgreSQL database name |
| `POSTGRES_USER` | `postgres` | PostgreSQL user |
| `POSTGRES_PASSWORD` | `postgres` | PostgreSQL password |
| `POSTGRES_MAX_CONN` | `10` | Maximum PostgreSQL connections |
| `POSTGRES_MIN_CONN` | `1` | Minimum PostgreSQL connections |
| `PORT` | `8080` | HTTP server port |

## Start The Database

Start PostgreSQL:

```bash
docker compose up -d postgres
```

Check that it is running:

```bash
docker compose ps
```

Stop the database:

```bash
docker compose down
```

To remove the persisted PostgreSQL volume as well:

```bash
docker compose down -v
```

## Run The API

Start the service:

```bash
go run ./api/cmd/server
```

The API listens on `http://localhost:8080` by default.

Test the current endpoint:

```bash
curl http://localhost:8080/api/v1/test/
```

Expected response:

```json
{"message":"success"}
```

## Swagger

Swagger UI is available after the API starts:

```text
http://localhost:8080/docs/api
```

Regenerate Swagger files after changing handler annotations:

```bash
swag init -g api/cmd/server/main.go --parseInternal -o api/docs
```

Generated Swagger files are committed under `api/docs`.

## Test

Run all tests:

```bash
go test ./...
```

Some integration tests may require PostgreSQL to be running with the values from
`.env` or `.env.example`.
