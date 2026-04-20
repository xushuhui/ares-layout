# Ares Layout

[English](README.md)

> 基于 Ares 框架的生产就绪应用模板，展示构建 RESTful API 的最佳实践。

Ares Layout 是一个使用 [Ares](https://github.com/xushuhui/ares) 框架构建的完整用户管理 API，遵循清洁架构原则，采用分层设计、MySQL 数据库和 Redis 缓存。

## 🌟 特性

- ✅ **清洁架构** - 受 go-kratos 启发的分层设计
- ✅ **类型安全的 SQL** - 使用 sqlc 实现编译时类型安全的数据库查询
- ✅ **Redis 缓存** - 集成缓存层以提升性能
- ✅ **RESTful API** - 设计良好的 REST API，遵循 HTTP 语义
- ✅ **OpenAPI/Swagger** - 自动生成 API 文档
- ✅ **配置管理** - 基于环境的配置管理
- ✅ **Docker 支持** - 容器化的 MySQL 和 Redis
- ✅ **生产就绪** - 错误处理、日志和监控钩子

## 📋 目录

- [项目概述](#项目概述)
- [架构](#架构)
- [项目结构](#项目结构)
- [快速开始](#快速开始)
- [开发指南](#开发指南)
- [API 文档](#api-文档)
- [配置](#配置)
- [测试](#测试)
- [部署](#部署)
- [最佳实践](#最佳实践)

## 🎯 项目概述

Ares Layout 展示了如何构建一个生产就绪的 Ares 应用程序，包括：

- **分层架构** - 关注点分离，边界清晰
- **数据库集成** - MySQL 与类型安全的 SQL 代码生成
- **缓存层** - Redis 性能优化
- **API 文档** - OpenAPI 规范生成
- **配置** - 灵活的基于 YAML 的配置

## 🏗️ 架构

### 分层设计

项目遵循 [go-kratos](https://github.com/go-kratos/kratos) 分层架构模式：

```
┌─────────────────────────────────────────┐
│         HTTP 层 (Server)                  │  HTTP 路由和中间件
├─────────────────────────────────────────┤
│        处理器层 (Handler)                 │  请求/响应处理
├─────────────────────────────────────────┤
│         业务层 (Biz)                      │  业务逻辑和用例
├─────────────────────────────────────────┤
│          数据层 (Data)                    │  数据访问和缓存
├─────────────────────────────────────────┤
│      基础设施 (MySQL, Redis)              │  外部服务
└─────────────────────────────────────────┘
```

### 层级职责

#### 1. **Server 层** (`internal/server/`)
- HTTP 路由配置
- 中间件设置（CORS、JWT、日志、恢复）
- 请求处理器注册

#### 2. **Handler 层** (`internal/handler/`)
- HTTP 请求/响应处理
- 输入验证
- 响应格式化
- 错误转换

#### 3. **Biz 层** (`internal/biz/`)
- 业务逻辑实现
- 用例编排
- 领域规则执行
- 事务管理

#### 4. **Data 层** (`internal/data/`)
- 数据库操作
- 缓存管理
- 外部服务集成
- 数据映射和转换

## 📁 项目结构

```
ares-layout/
├── main.go                    # 应用入口
├── go.mod                     # Go 模块定义
├── go.sum                     # 依赖校验和
├── sqlc.yaml                  # sqlc 配置
├── Makefile                   # 构建自动化
├── openapi.yaml               # OpenAPI 规范（生成）
├── config/                    # 配置文件
│   └── config.yaml            # 应用配置
├── sql/                       # 数据库 schema 和查询
│   ├── schema.sql             # 数据库表结构
│   └── queries/               # SQL 查询定义
│       └── users.sql          # 用户相关查询
├── internal/                  # 私有应用代码
│   ├── conf/                  # 配置加载
│   │   └── config.go          # 配置结构和加载器
│   ├── server/                # 服务器层
│   │   └── http.go            # HTTP 服务器设置
│   ├── handler/               # 处理器层
│   │   └── user.go            # 用户 HTTP 处理器
│   ├── biz/                   # 业务逻辑层
│   │   └── user.go            # 用户业务逻辑
│   └── data/                  # 数据访问层
│       ├── data.go            # 数据层初始化
│       ├── redis.go           # Redis 封装
│       ├── user.go            # 用户仓储
│       └── model/             # sqlc 生成代码
│           ├── models.go      # 数据库模型
│           ├── db.go          # 数据库接口
│           └── users.sql.go   # 生成的 SQL 代码
├── test/                      # 测试文件
│   ├── openapi.go             # OpenAPI 测试辅助
│   └── openapi_test.go        # API 验证测试
└── deploy/                    # 部署文件
    └── docker-compose.yml     # 开发依赖
```

## 🚀 快速开始

### 前置要求

- Go 1.21 或更高版本
- MySQL 8.0+
- Redis 7.0+
- Docker（可选，用于容器化依赖）

### 安装步骤

1. **克隆仓库**
```bash
git clone https://github.com/xushuhui/ares-layout.git
cd ares-layout
```

2. **安装依赖**
```bash
go mod download
```

3. **启动开发环境**
```bash
# 使用 Docker 启动 MySQL 和 Redis
docker-compose -f deploy/docker-compose.yml up -d

# 或手动启动
mysql -u root -p < sql/schema.sql
redis-server
```

4. **配置应用**

编辑 `config/config.yaml`：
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

5. **运行应用**
```bash
go run main.go
```

服务将在 `http://localhost:8080` 启动

## 📚 API 文档

### 端点列表

| 方法 | 端点 | 描述 |
|--------|----------|-------------|
| POST | `/api/users` | 创建新用户 |
| GET | `/api/users` | 获取用户列表 |
| GET | `/api/users/:id` | 根据 ID 获取用户 |
| PUT | `/api/users/:id` | 更新用户 |
| DELETE | `/api/users/:id` | 删除用户 |

### 使用示例

#### 创建用户
```bash
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{
    "name": "张三",
    "email": "zhangsan@example.com"
  }'

# 响应
{
  "id": 1,
  "name": "张三",
  "email": "zhangsan@example.com",
  "created_at": "2026-01-08T10:00:00Z",
  "updated_at": "2026-01-08T10:00:00Z"
}
```

#### 获取用户列表
```bash
curl http://localhost:8080/api/users

# 响应
{
  "users": [
    {
      "id": 1,
      "name": "张三",
      "email": "zhangsan@example.com",
      "created_at": "2026-01-08T10:00:00Z",
      "updated_at": "2026-01-08T10:00:00Z"
    }
  ]
}
```

#### 获取单个用户
```bash
curl http://localhost:8080/api/users/1

# 响应
{
  "id": 1,
  "name": "张三",
  "email": "zhangsan@example.com",
  "created_at": "2026-01-08T10:00:00Z",
  "updated_at": "2026-01-08T10:00:00Z"
}
```

#### 更新用户
```bash
curl -X PUT http://localhost:8080/api/users/1 \
  -H "Content-Type: application/json" \
  -d '{
    "name": "李四",
    "email": "lisi@example.com"
  }'

# 响应
{
  "id": 1,
  "name": "李四",
  "email": "lisi@example.com",
  "created_at": "2026-01-08T10:00:00Z",
  "updated_at": "2026-01-08T12:30:00Z"
}
```

#### 删除用户
```bash
curl -X DELETE http://localhost:8080/api/users/1

# 响应
{
  "message": "用户删除成功"
}
```

### OpenAPI 文档

生成并查看 OpenAPI 规范：

```bash
make openapi
```

这将生成 `openapi.yaml`，可以通过以下方式查看：
- [Swagger Editor](https://editor.swagger.io/)
- [Swagger UI](https://petstore.swagger.io/)
- VS Code OpenAPI 扩展

## 🔧 开发指南

### 修改数据库表结构

1. **修改 schema**
```bash
# 编辑数据库表结构
vim sql/schema.sql
```

2. **更新查询**
```bash
# 编辑 SQL 查询
vim sql/queries/users.sql
```

3. **重新生成代码**
```bash
# 重新生成类型安全的 SQL 代码
sqlc generate
```

4. **更新仓储**
```bash
# 更新数据层实现
vim internal/data/user.go
```

### 添加新端点

1. **定义业务逻辑** (`internal/biz/`)
```go
type UserUsecase interface {
    Create(ctx context.Context, user *User) error
}
```

2. **实现处理器** (`internal/handler/`)
```go
func (h *UserHandler) Create(c *ares.Context) error {
    // 处理器实现
}
```

3. **注册路由** (`internal/server/`)
```go
app.POST("/api/users", userHandler.Create)
```

### 配置

应用使用基于 YAML 的配置：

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

### 可用命令

```bash
# 运行应用
go run main.go

# 运行测试
go test ./...

# 生成 OpenAPI 规范
make openapi

# 使用竞态检测器运行
go run -race main.go

# 构建生产版本
go build -o bin/app main.go
```

## 🧪 测试

### 运行测试

```bash
# 运行所有测试
go test ./...

# 运行测试并显示覆盖率
go test ./... -cover

# 运行测试并显示详细输出
go test ./... -v
```

### API 验证测试

```bash
# 运行 OpenAPI 验证测试
go test ./test/... -v
```

## 🚢 部署

### 构建生产版本

```bash
# 构建二进制文件
go build -ldflags="-s -w" -o bin/ares-layout main.go

# 运行二进制文件
./bin/ares-layout
```

### Docker 部署

创建 `Dockerfile`：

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

构建和运行：

```bash
docker build -t ares-layout .
docker run -p 8080:8080 ares-layout
```

## 📖 最佳实践

### 1. 层级分离

**应该做：**
- 保持层级独立
- 使用接口进行层级通信
- 让每个层级只有一个职责

**不应该做：**
- 跳过层级（例如：handler 直接调用 data）
- 在层级内混合职责
- 创建循环依赖

### 2. 错误处理

```go
// 业务层错误
var (
    ErrUserNotFound = errors.New("用户不存在")
    ErrInvalidEmail = errors.New("邮箱格式无效")
)

// 从业务逻辑返回错误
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

### 3. 配置管理

```go
// 对敏感数据使用环境变量
import _ "github.com/joho/godotenv/autoload"

// 从文件和环境加载配置
cfg := conf.LoadBootstrap()
```

### 4. 数据库事务

```go
// 对多个操作使用事务
func (r *UserRepo) CreateWithProfile(ctx context.Context, user *User, profile *Profile) error {
    tx, err := r.db.BeginTx(ctx, nil)
    if err != nil {
        return err
    }
    defer tx.Rollback()

    // 执行操作
    if err := r.createUser(tx, user); err != nil {
        return err
    }
    if err := r.createProfile(tx, profile); err != nil {
        return err
    }

    return tx.Commit()
}
```

### 5. 缓存策略

```go
// Cache-aside 模式
func (r *UserRepo) FindByID(ctx context.Context, id int64) (*User, error) {
    // 先尝试缓存
    cached, err := r.cache.Get(ctx, fmt.Sprintf("user:%d", id))
    if err == nil && cached != nil {
        return cached, nil
    }

    // 查询数据库
    user, err := r.queries.GetUserByID(ctx, id)
    if err != nil {
        return nil, err
    }

    // 更新缓存
    r.cache.Set(ctx, fmt.Sprintf("user:%d", id), user, time.Hour)
    return user, nil
}
```

## 🔗 相关项目

### Ares 生态系统

- **[Ares](https://github.com/xushuhui/ares)** - 轻量级 Go Web 框架（核心）
- **[Ares Contrib](https://github.com/xushuhui/ares-contrib)** - 扩展中间件集合
- **[Aresctl](https://github.com/xushuhui/aresctl)** - 开发命令行工具

### 工具与灵感来源

- **[Go-Kratos](https://github.com/go-kratos/kratos)** - 架构灵感来源
- **[sqlc](https://sqlc.dev/)** - 类型安全的 SQL 生成器

### 使用 Aresctl 快速开始

为本项目生成 OpenAPI 文档：

```bash
# 安装 aresctl
go install github.com/xushuhui/aresctl@latest

# 生成 OpenAPI 规范
aresctl openapi

# 查看生成的规范
cat openapi.yaml
```

## 📝 许可证

MIT 许可证 - 详见 [LICENSE](LICENSE) 文件。

## 🤝 贡献

欢迎贡献！请随时提交 Pull Request。

## 💡 提示

1. **从简单开始** - 从基础 CRUD 开始，然后增加复杂性
2. **早期测试** - 边开发边编写测试
3. **监控性能** - 明智地使用 Redis 缓存
4. **保护 API** - 添加身份验证和授权
5. **记录变更** - 保持 OpenAPI 规范更新

---

**使用 [Ares](https://github.com/xushuhui/ares) 框架构建 ❤️**
