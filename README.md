# Ares Layout

[中文文档](README.zh.md)

> A production-ready application template demonstrating best practices for building RESTful APIs with the Ares framework.

Ares Layout is a complete user management API built with [Ares](https://github.com/xushuhui/ares) framework, following clean architecture principles with layered design, MySQL database, and Redis caching.

## 🌟 Features

- ✅ **Clean Architecture** - Go-kratos inspired layered design
- ✅ **Type-Safe SQL** - Using sqlc for compile-time safe database queries
- ✅ **Redis Caching** - Integrated caching layer for performance
- ✅ **RESTful API** - Well-designed REST API with proper HTTP semantics
- ✅ **OpenAPI/Swagger** - Auto-generated API documentation
- ✅ **Configuration Management** - Environment-based configuration
- ✅ **Docker Support** - Containerized MySQL and Redis
- ✅ **Production Ready** - Error handling, logging, and monitoring hooks

## 📋 Table of Contents

- [Project Overview](#project-overview)
- [Architecture](#architecture)
- [Project Structure](#project-structure)
- [Quick Start](#quick-start)
- [Development Guide](#development-guide)
- [API Documentation](#api-documentation)
- [Configuration](#configuration)
- [Testing](#testing)
- [Deployment](#deployment)
- [Best Practices](#best-practices)

## 🎯 Project Overview

Ares Layout demonstrates how to structure a production-ready Ares application with:

- **Layered Architecture** - Separation of concerns with clear boundaries
- **Database Integration** - MySQL with type-safe SQL code generation
- **Caching Layer** - Redis for performance optimization
- **API Documentation** - OpenAPI specification generation
- **Configuration** - Flexible YAML-based configuration

## 🏗️ Architecture

### Layered Design

The project follows the [go-kratos](https://github.com/go-kratos/kratos) layered architecture pattern:

```
┌─────────────────────────────────────────┐
│           HTTP Layer (Server)            │  HTTP routing & middleware
├─────────────────────────────────────────┤
│         Handler Layer (API)              │  Request/Response handling
├─────────────────────────────────────────┤
│          Business Layer (Biz)            │  Business logic & use cases
├─────────────────────────────────────────┤
│           Data Layer (Data)              │  Data access & caching
├─────────────────────────────────────────┤
│    Infrastructure (MySQL, Redis)         │  External services
└─────────────────────────────────────────┘
```

### Layer Responsibilities

#### 1. **Server Layer** (`internal/server/`)
- HTTP routing configuration
- Middleware setup (CORS, JWT, Logging, Recovery)
- Request handler registration

#### 2. **Handler Layer** (`internal/handler/`)
- HTTP request/response handling
- Input validation
- Response formatting
- Error translation

#### 3. **Business Layer** (`internal/biz/`)
- Business logic implementation
- Use case orchestration
- Domain rules enforcement
- Transaction management

#### 4. **Data Layer** (`internal/data/`)
- Database operations
- Cache management
- External service integration
- Data mapping and transformation

## 📁 Project Structure

```
ares-layout/
├── main.go                    # Application entry point
├── go.mod                     # Go module definition
├── go.sum                     # Dependency checksums
├── sqlc.yaml                  # sqlc configuration
├── Makefile                   # Build automation
├── openapi.yaml               # OpenAPI specification (generated)
├── config/                    # Configuration files
│   └── config.yaml            # Application configuration
├── sql/                       # Database schema and queries
│   ├── schema.sql             # Database schema
│   └── queries/               # SQL query definitions
│       └── users.sql          # User-related queries
├── internal/                  # Private application code
│   ├── conf/                  # Configuration loading
│   │   └── config.go          # Config structures and loader
│   ├── server/                # Server layer
│   │   └── http.go            # HTTP server setup
│   ├── handler/               # Handler layer
│   │   └── user.go            # User HTTP handlers
│   ├── biz/                   # Business logic layer
│   │   └── user.go            # User business logic
│   └── data/                  # Data access layer
│       ├── data.go            # Data layer initialization
│       ├── redis.go           # Redis wrapper
│       ├── user.go            # User repository
│       └── model/             # sqlc generated code
│           ├── models.go      # Database models
│           ├── db.go          # Database interface
│           └── users.sql.go   # Generated SQL code
├── test/                      # Test files
│   ├── openapi.go             # OpenAPI test helper
│   └── openapi_test.go        # API validation tests
└── deploy/                    # Deployment files
    └── docker-compose.yml     # Development dependencies
```

## 🚀 Quick Start

### Prerequisites

- Go 1.21 or higher
- MySQL 8.0+
- Redis 7.0+
- Docker (optional, for containerized dependencies)

### Installation

1. **Clone the repository**
```bash
git clone https://github.com/xushuhui/ares-layout.git
cd ares-layout
```

2. **Install dependencies**
```bash
go mod download
```

3. **Start development environment**
```bash
# Start MySQL and Redis using Docker
docker-compose -f deploy/docker-compose.yml up -d

# Or start them manually
mysql -u root -p < sql/schema.sql
redis-server
```

4. **Configure the application**

Edit `config/config.yaml`:
```yaml
server:
  port: ":8080"
  read_timeout: 15s
  write_timeout: 15s

database:
  dsn: "root:password@tcp(localhost:3306)/ares_db?parseTime=true"

redis:
  addr: "localhost:6379"
  password: ""
  db: 0
```

5. **Run the application**
```bash
go run main.go
```

The service will start at `http://localhost:8080`

## 📚 API Documentation

### Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/users` | Create a new user |
| GET | `/api/users` | List all users |
| GET | `/api/users/:id` | Get user by ID |
| PUT | `/api/users/:id` | Update user |
| DELETE | `/api/users/:id` | Delete user |

### Examples

#### Create User
```bash
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com"
  }'

# Response
{
  "id": 1,
  "name": "John Doe",
  "email": "john@example.com",
  "created_at": "2026-01-08T10:00:00Z",
  "updated_at": "2026-01-08T10:00:00Z"
}
```

#### List Users
```bash
curl http://localhost:8080/api/users

# Response
{
  "users": [
    {
      "id": 1,
      "name": "John Doe",
      "email": "john@example.com",
      "created_at": "2026-01-08T10:00:00Z",
      "updated_at": "2026-01-08T10:00:00Z"
    }
  ]
}
```

#### Get User
```bash
curl http://localhost:8080/api/users/1

# Response
{
  "id": 1,
  "name": "John Doe",
  "email": "john@example.com",
  "created_at": "2026-01-08T10:00:00Z",
  "updated_at": "2026-01-08T10:00:00Z"
}
```

#### Update User
```bash
curl -X PUT http://localhost:8080/api/users/1 \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Jane Doe",
    "email": "jane@example.com"
  }'

# Response
{
  "id": 1,
  "name": "Jane Doe",
  "email": "jane@example.com",
  "created_at": "2026-01-08T10:00:00Z",
  "updated_at": "2026-01-08T12:30:00Z"
}
```

#### Delete User
```bash
curl -X DELETE http://localhost:8080/api/users/1

# Response
{
  "message": "User deleted successfully"
}
```

### OpenAPI Documentation

Generate and view the OpenAPI specification:

```bash
make openapi
```

This generates `openapi.yaml` which can be viewed with:
- [Swagger Editor](https://editor.swagger.io/)
- [Swagger UI](https://petstore.swagger.io/)
- VS Code OpenAPI extension

## 🔧 Development Guide

### Database Schema Changes

1. **Modify schema**
```bash
# Edit database schema
vim sql/schema.sql
```

2. **Update queries**
```bash
# Edit SQL queries
vim sql/queries/users.sql
```

3. **Regenerate code**
```bash
# Regenerate type-safe SQL code
sqlc generate
```

4. **Update repository**
```bash
# Update data layer implementation
vim internal/data/user.go
```

### Adding New Endpoints

1. **Define business logic** (`internal/biz/`)
```go
type UserUsecase interface {
    Create(ctx context.Context, user *User) error
}
```

2. **Implement handler** (`internal/handler/`)
```go
func (h *UserHandler) Create(c *ares.Context) error {
    // Handler implementation
}
```

3. **Register routes** (`internal/server/`)
```go
app.POST("/api/users", userHandler.Create)
```

### Configuration

The application uses YAML-based configuration:

```yaml
server:
  port: ":8080"
  read_timeout: 15s
  write_timeout: 15s
  idle_timeout: 60s

database:
  dsn: "user:password@tcp(localhost:3306)/database?parseTime=true"
  max_open_conns: 100
  max_idle_conns: 10
  conn_max_lifetime: 3600s

redis:
  addr: "localhost:6379"
  password: ""
  db: 0
  pool_size: 10

log:
  level: "info"
  format: "json"
```

### Available Commands

```bash
# Run the application
go run main.go

# Run tests
go test ./...

# Generate OpenAPI spec
make openapi

# Run with race detector
go run -race main.go

# Build for production
go build -o bin/app main.go
```

## 🧪 Testing

### Run Tests

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test ./... -cover

# Run tests with verbose output
go test ./... -v
```

### API Validation Tests

```bash
# Run OpenAPI validation tests
go test ./test/... -v
```

## 🚢 Deployment

### Build for Production

```bash
# Build binary
go build -ldflags="-s -w" -o bin/ares-layout main.go

# Run binary
./bin/ares-layout
```

### Docker Deployment

Create a `Dockerfile`:

```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o bin/app main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/bin/app .
EXPOSE 8080
CMD ["./app"]
```

Build and run:

```bash
docker build -t ares-layout .
docker run -p 8080:8080 ares-layout
```

## 📖 Best Practices

### 1. Layer Separation

**DO:**
- Keep layers independent
- Use interfaces for layer communication
- Let each layer have a single responsibility

**DON'T:**
- Skip layers (e.g., handler calling data directly)
- Mix responsibilities within a layer
- Create circular dependencies

### 2. Error Handling

```go
// Business layer errors
var (
    ErrUserNotFound = errors.New("user not found")
    ErrInvalidEmail = errors.New("invalid email format")
)

// Return errors from business logic
func (uc *UserUsecase) Get(ctx context.Context, id int64) (*User, error) {
    user, err := uc.repo.FindByID(ctx, id)
    if err != nil {
        return nil, err
    }
    if user == nil {
        return nil, ErrUserNotFound
    }
    return user, nil
}
```

### 3. Configuration Management

```go
// Use environment variables for sensitive data
import _ "github.com/joho/godotenv/autoload"

// Load configuration from file and environment
cfg := conf.LoadBootstrap()
```

### 4. Database Transactions

```go
// Use transactions for multiple operations
func (r *UserRepo) CreateWithProfile(ctx context.Context, user *User, profile *Profile) error {
    tx, err := r.db.BeginTx(ctx, nil)
    if err != nil {
        return err
    }
    defer tx.Rollback()

    // Execute operations
    if err := r.createUser(tx, user); err != nil {
        return err
    }
    if err := r.createProfile(tx, profile); err != nil {
        return err
    }

    return tx.Commit()
}
```

### 5. Caching Strategy

```go
// Cache-aside pattern
func (r *UserRepo) FindByID(ctx context.Context, id int64) (*User, error) {
    // Try cache first
    cached, err := r.cache.Get(ctx, fmt.Sprintf("user:%d", id))
    if err == nil && cached != nil {
        return cached, nil
    }

    // Query database
    user, err := r.queries.GetUserByID(ctx, id)
    if err != nil {
        return nil, err
    }

    // Update cache
    r.cache.Set(ctx, fmt.Sprintf("user:%d", id), user, time.Hour)
    return user, nil
}
```

## 🔗 Related Projects

### Ares Ecosystem

- **[Ares](https://github.com/xushuhui/ares)** - Lightweight Go web framework (core)
- **[Ares Contrib](https://github.com/xushuhui/ares-contrib)** - Extended middleware collection
- **[Aresctl](https://github.com/xushuhui/aresctl)** - Command-line tool for development

### Tools & Inspiration

- **[Go-Kratos](https://github.com/go-kratos/kratos)** - Architecture inspiration
- **[sqlc](https://sqlc.dev/)** - Type-safe SQL generator

### Quick Start with Aresctl

Generate OpenAPI documentation for this project:

```bash
# Install aresctl
go install github.com/xushuhui/aresctl@latest

# Generate OpenAPI spec
aresctl openapi

# View the generated specification
cat openapi.yaml
```

## 📝 License

MIT License - see [LICENSE](LICENSE) for details.

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## 💡 Tips

1. **Start Simple** - Begin with basic CRUD, then add complexity
2. **Test Early** - Write tests as you develop
3. **Monitor Performance** - Use Redis caching wisely
4. **Secure Your API** - Add authentication and authorization
5. **Document Changes** - Keep OpenAPI spec updated

---

**Built with ❤️ using [Ares](https://github.com/xushuhui/ares) framework**
