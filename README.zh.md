# Ares Layout - 用户 CRUD API

[English](README.md)

基于 ares 框架的用户管理 API，采用 go-kratos 分层架构，包含 MySQL 和 Redis 集成。

## 项目结构

```
ares-layout/
├── main.go              # 应用入口
├── internal/
│   ├── server/         # 服务器配置
│   ├── handler/        # HTTP 处理层
│   ├── biz/            # 业务逻辑层
│   ├── data/           # 数据访问层
│   │   ├── model/      # sqlc 生成的代码
│   │   └── user.go     # 数据访问实现
│   └── config/         # 配置
├── sql/
│   ├── schema.sql      # 数据库表结构
│   └── queries/        # SQL 查询
├── test/
│   ├── openapi.go      # OpenAPI 生成器
│   └── openapi_test.go # OpenAPI 测试
└── sqlc.yaml           # sqlc 配置
```

## 分层架构

采用 go-kratos 的分层设计：

- **server**: HTTP 路由配置
- **handler**: 处理 HTTP 请求/响应
- **biz**: 业务逻辑和用例
- **data**: 数据访问和缓存
  - **model**: sqlc 生成的类型安全 SQL 代码

## 功能特性

- ✅ 用户增删改查 (CRUD)
- ✅ MySQL 数据库 (使用 sqlc)
- ✅ Redis 缓存
- ✅ RESTful API
- ✅ 分层架构
- ✅ OpenAPI 规范生成

## 快速开始

### 1. 启动 MySQL 和 Redis

```bash
docker-compose up -d
```

### 2. 安装依赖

```bash
go mod tidy
```

### 3. 运行服务

```bash
go run main.go
```

服务将在 `http://localhost:8080` 启动

## API 接口

### 创建用户
```bash
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{"name":"张三","email":"zhangsan@example.com"}'
```

### 获取用户列表
```bash
curl http://localhost:8080/api/users
```

### 获取单个用户
```bash
curl http://localhost:8080/api/users/1
```

### 更新用户
```bash
curl -X PUT http://localhost:8080/api/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name":"李四","email":"lisi@example.com"}'
```

### 删除用户
```bash
curl -X DELETE http://localhost:8080/api/users/1
```

## 配置

编辑 `config.yaml` 文件：

```yaml
server:
  port: ":8080"

database:
  dsn: "root:password@tcp(localhost:3306)/ares_db?parseTime=true"

redis:
  addr: "localhost:6379"
  password: ""
  db: 0
```

## 开发

### 生成 OpenAPI 规范

```bash
make openapi
```

这将从路由定义和 API 结构生成 `openapi.yaml` 文件。

### 修改数据库表结构

1. 编辑 `sql/schema.sql`
2. 编辑 `sql/queries/users.sql`
3. 运行 `sqlc generate` 重新生成代码
