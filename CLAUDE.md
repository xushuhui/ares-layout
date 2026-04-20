# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Ares Layout is a production-ready Go application template built with the [Ares framework](https://github.com/xushuhui/ares), demonstrating clean architecture principles for building RESTful APIs. It implements a user management system with MySQL database and Redis caching.

## Architecture

The project follows a **4-layer architecture** inspired by [go-kratos](https://github.com/go-kratos/kratos):

1. **Server Layer** (`internal/server/`) - HTTP routing, middleware setup
2. **Handler Layer** (`internal/handler/`) - Request/response handling, input validation
3. **Business Layer** (`internal/biz/`) - Business logic, use case orchestration
4. **Data Layer** (`internal/data/`) - Database operations, caching, data mapping

**Critical architectural rules:**
- Layers communicate through interfaces defined in the business layer
- Dependencies flow inward: Server → Handler → Biz → Data
- Never skip layers (e.g., handler must not call data directly)
- Business layer defines repository interfaces; data layer implements them

## Dependency Injection Pattern

The application uses **manual dependency injection** in `main.go`:

```go
// 1. Initialize data layer with database and Redis
d, cleanup, err := data.NewData(cfg)

// 2. Create sqlc queries wrapper
queries := data.NewQueries(d)

// 3. Create repository (implements biz.UserRepo interface)
userRepo := data.NewUserRepo(queries, d.Redis)

// 4. Create use case with repository
userUsecase := biz.NewUserUsecase(userRepo)

// 5. Create handler with use case
userHandler := handler.NewUserHandler(userUsecase)

// 6. Create HTTP server with handler
app := server.NewHTTPServer(userHandler)
```

When adding new features, follow this same pattern: Data → Biz → Handler → Server.

## Database Management with sqlc

This project uses [sqlc](https://sqlc.dev/) for type-safe SQL code generation:

1. **Schema**: Define tables in `sql/schema.sql`
2. **Queries**: Write SQL queries in `sql/queries/*.sql` with sqlc annotations
3. **Generate**: Run `sqlc generate` to create Go code in `internal/data/model/`
4. **Use**: Access generated code through `*model.Queries` in repositories

**Important**: Never manually edit files in `internal/data/model/` - they are auto-generated.

## Common Commands

```bash
# Run the application
go run main.go

# Run tests
go test ./...

# Run tests with coverage
go test ./... -cover

# Generate OpenAPI specification
make openapi

# Regenerate sqlc code after schema/query changes
sqlc generate

# Start development dependencies (MySQL + Redis)
docker-compose -f deploy/docker-compose.yml up -d

# Build for production
go build -ldflags="-s -w" -o bin/ares-layout main.go
```

## Configuration

Configuration is loaded from `config/config.yaml` via `conf.LoadBootstrap()`. The config structure is defined in `internal/conf/config.go`.

Key configuration sections:
- `server.port` - HTTP server port
- `database.dsn` - MySQL connection string (format: `user:password@tcp(host:port)/database?parseTime=true`)
- `redis.addr` - Redis server address

## Adding New Features

### 1. Define Business Interface (Biz Layer)

In `internal/biz/`, define the repository interface and use case:

```go
type FeatureRepo interface {
    Create(ctx context.Context, item *Item) error
    Get(ctx context.Context, id int64) (*Item, error)
}

type FeatureUsecase struct {
    repo FeatureRepo
}

func NewFeatureUsecase(repo FeatureRepo) *FeatureUsecase {
    return &FeatureUsecase{repo: repo}
}
```

### 2. Implement Repository (Data Layer)

In `internal/data/`, implement the repository interface:

```go
type featureRepo struct {
    queries *model.Queries
    redis   *redis.Client
}

func NewFeatureRepo(queries *model.Queries, rdb *redis.Client) biz.FeatureRepo {
    return &featureRepo{queries: queries, redis: rdb}
}
```

### 3. Create Handler (Handler Layer)

In `internal/handler/`, create HTTP handlers:

```go
type FeatureHandler struct {
    uc *biz.FeatureUsecase
}

func NewFeatureHandler(uc *biz.FeatureUsecase) *FeatureHandler {
    return &FeatureHandler{uc: uc}
}

func (h *FeatureHandler) Create(c *ares.Context) error {
    // Handle request
}
```

### 4. Register Routes (Server Layer)

In `internal/server/http.go`, register the routes:

```go
api.POST("/features", featureHandler.Create)
api.GET("/features/{id}", featureHandler.Get)
```

### 5. Wire Dependencies (main.go)

Add dependency injection in `main.go`:

```go
featureRepo := data.NewFeatureRepo(queries, d.Redis)
featureUsecase := biz.NewFeatureUsecase(featureRepo)
featureHandler := handler.NewFeatureHandler(featureUsecase)
```

## Caching Strategy

The data layer implements a **cache-aside pattern** with Redis:

1. Check Redis cache first
2. On cache miss, query database
3. Store result in cache with TTL (typically 5 minutes)
4. Invalidate cache on updates/deletes

Example from `internal/data/user.go:40-62`.

## OpenAPI Generation

The project includes a custom OpenAPI generator in `test/openapi.go`:

- Parses route definitions from `internal/server/` directory
- Parses request/response schemas from `api/` directory
- Generates `openapi.yaml` specification
- Run via `make openapi` or `go test -v -run TestGenerateOpenAPI ./test`

When adding new endpoints:
1. Define request/response structs in `api/` with JSON tags
2. Add route in `internal/server/http.go` with comment above route registration
3. Run `make openapi` to regenerate specification

## Testing

- Unit tests should be placed alongside the code they test
- API validation tests are in `test/openapi_test.go`
- Use `go test ./...` to run all tests

## Error Handling

- Define domain errors in the business layer (e.g., `biz.ErrUserNotFound`)
- Return errors up the stack; translate to HTTP responses in handlers
- Use `errors.Is()` for error comparison (e.g., checking for `sql.ErrNoRows`)

## Database Transactions

For multi-operation transactions, use the `Data.Transaction` helper:

```go
err := d.Transaction(ctx, func(qtx *model.Queries) error {
    // Execute multiple operations with qtx
    return nil
})
```

Example in `internal/data/data.go:65-78`.
