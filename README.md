# Go API app Template

An **opinionated** DIY template for Golang JSON API applications

![Build status](https://github.com/prutya/go-api-template/actions/workflows/main.yml/badge.svg)

## What's in the box?

### App
- [x] Router ([chi](https://github.com/go-chi/chi))
- [x] Client IP detection with [trusted proxies](docs/trusted-proxies.md)
- [x] Request ID middleware
- [x] Error recovery middleware
- [x] CORS middleware ([chi](https://github.com/go-chi/cors))
- [x] Compatibility with standard library (net/http) middleware
- [x] Error handling
- [x] Secure Configurable Authentication (based on Refresh Tokens)
- [x] Transactional Emails via [Scaleway](https://www.scaleway.com/)
- [x] CAPTCHA via [Cloudflare Turnstile](https://www.cloudflare.com/application-services/products/turnstile/)

### Database
- [x] ORM ([bun](https://github.com/uptrace/bun))
- [x] Language-agnostic database migration toolkit ([dbmate](https://github.com/amacneil/dbmate))

### Background jobs processing
- [x] Background jobs processing setup via [Asynq](https://github.com/hibiken/asynq)

### Quality control
- [x] Testing setup ([ginkgo](https://github.com/onsi/ginkgo))
- [x] Github Actions Test job
- [x] Github Actions Lint job ([golangci-lint](https://github.com/golangci/golangci-lint))

### Misc
- [x] Structured logger ([slog](https://go.dev/blog/slog))
- [x] [Configuration](docs/configuration.md) ([viper](https://github.com/spf13/viper))

### Development and deployment
- [x] Docker Compose setup for development
- [x] Multi-stage Dockerfile
- [x] Hot-reload via [Air](https://github.com/air-verse/air)

## Prerequisites

- [Install mise](https://mise.jdx.dev/getting-started.html) and activate it in your shell
- [Install Docker](https://docs.docker.com/get-started/)

## Running the app locally

### 1. Install Go and Air

From the project root, review and trust `mise.toml`, then install the tools.
mise reads the Go version from `go.mod` and the Air version from `mise.toml`.

```sh
mise trust
mise install
```

### 2. Install packages

```sh
go mod download
```

### 3. Start PostgreSQL and Redis

This starts both services in the background and waits for their health checks to pass.

```sh
mise run dev:deps
```

### 4. Run database migrations

This applies pending migrations with dbmate, then uses PostgreSQL 19's
`pg_dump` to refresh `db/schema.sql`.

```sh
mise run db:migrate
```

### 5. Seed the database

Run this once after migrating a fresh database. It creates the development
user `user@example.com` and fails if that email already exists.

```sh
mise run db:seed
```

### 6. Start the app

After the initial database setup, `mise run dev` starts PostgreSQL and Redis
if needed, then runs the server, worker, and scheduler in parallel with Air hot reload.

```sh
mise run dev
```

To start services individually, use `mise run server`, `mise run worker`, or
`mise run scheduler`. Each command starts PostgreSQL and Redis if needed and
waits for both to be healthy before launching Air.

Within this checkout, each command reserves the services it runs before starting
Docker Compose. A duplicate invocation exits immediately and shows the PID of
the active session.

Press Ctrl+C to stop the Air processes. PostgreSQL and Redis keep running
until you stop them with `mise run dev:deps:stop`.

To run only the server, choose one of the following commands.

```sh
# With Air hot reload
mise run server

# Or (without hot reload)
go run -tags=debug cmd/server/main.go
```

### Recreating the database

Stop the app and close any other connections to the development database first.
`db:drop` asks for confirmation before permanently deleting the database and
its data. `db:create` creates an empty database. Run migrations separately.

```sh
mise run db:drop
mise run db:create
mise run db:migrate
```

## Running the background jobs processor locally

### 1. Set up the database
Make sure that steps 1-4 from **Running the app locally** are completed

### 2. Start the worker
```sh
# With Air hot reload
mise run worker

# Or (without hot reload)
go run -tags=debug cmd/worker/main.go
```

## Running the background jobs scheduler (CRON-like) locally

### 1. Set up the database
Make sure that steps 1-4 from **Running the app locally** are completed

### 2. Start the scheduler
```sh
# With Air hot reload
mise run scheduler

# Or (without hot reload)
go run -tags=debug cmd/scheduler/main.go
```

## Running tests

```sh
mise run test
```

## Running the linter

```sh
mise run lint
```

## Building the production image

Server, worker and scheduler binaries will be in the same image

```sh
docker build . --tag go-api-template:latest
```

## Enabling linters in IDE
https://golangci-lint.run/docs/welcome/integrations/
