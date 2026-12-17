# 全项目代码审计（2026-05-15）

## 审计范围

`main.go`, `api/`, `internal/biz/`, `internal/data/`, `internal/handler/`, `internal/server/`, `internal/conf/`

---

## 问题分级

### P0：影响稳定性或数据一致性

**P0-1 — `data/data.go:22-29` — `log.Fatal` 绕过 defer cleanup**

`NewDB` 和 `NewRedis` 内部调用 `log.Fatal`，直接调用 `os.Exit`。`main.go:19` 的 `defer cleanup()` 永远不会执行，导致已打开的连接资源泄漏。

- 影响：DB/Redis 连接在初始化失败时无法优雅关闭。
- 建议：改为返回 `error`，由 `NewData` 传递给调用方，让 `main.go` 的 `log.Fatal` 统一处理。

```go
// 改为
func NewDB(cfg *conf.Database) (*sql.DB, error) {
    db, err := sql.Open("mysql", cfg.DSN)
    if err != nil {
        return nil, err
    }
    if err := db.Ping(); err != nil {
        return nil, err
    }
    return db, nil
}
```

---

**P0-2 — `data/data.go` — DB 连接池无上限**

`sql.Open` 后未设置 `SetMaxOpenConns` / `SetMaxIdleConns` / `SetConnMaxLifetime`。默认无限制，高并发下会耗尽 MySQL 连接数导致服务崩溃。

- 影响：生产流量突增时 "too many connections" 崩溃。
- 建议：在 `NewDB` 中添加：

```go
database.SetMaxOpenConns(25)
database.SetMaxIdleConns(10)
database.SetConnMaxLifetime(5 * time.Minute)
```

---

**P0-3 — `handler/user.go:41` — `==` 比较 error 而非 `errors.Is`**

```go
if err == biz.ErrUserNotFound {  // 危险
```

若 biz 层或 data 层将错误 wrap（`fmt.Errorf("...: %w", biz.ErrUserNotFound)`），此比较永远为 `false`，404 变成 500。

- 影响：error 被包装时，用户请求不存在的资源返回 500 而非 404。
- 建议：改为 `errors.Is(err, biz.ErrUserNotFound)`。

---

**P0-4 — `data/user.go:113,122` — cache 失效错误被吞**

```go
r.redis.Del(ctx, fmt.Sprintf("user:%d", user.ID))  // 返回值丢弃
```

Update 和 Delete 后若 Redis Del 失败，缓存未清除，后续 Get 返回脏数据。

- 影响：数据更新后旧数据继续被命中，直到 TTL（5分钟）自然过期。
- 建议：检查错误并记录日志，或接受失败但至少 log：

```go
if err := r.redis.Del(ctx, cacheKey).Err(); err != nil {
    log.Printf("cache invalidation failed for user:%d: %v", user.ID, err)
}
```

---

### P1：影响可维护性

**P1-1 — `data/user.go:58` — `json.Marshal` 错误被忽略**

```go
data, _ := json.Marshal(u)
r.redis.Set(ctx, cacheKey, data, 5*time.Minute)
```

Marshal 失败时 `data` 为 `nil`，Redis 写入空值。后续 `Get` 命中缓存但 Unmarshal 失败，不断回源 DB（缓存穿透）。

- 建议：检查 marshal 错误，失败则跳过写缓存。

```go
if data, err := json.Marshal(u); err == nil {
    r.redis.Set(ctx, cacheKey, data, 5*time.Minute)
}
```

---

**P1-2 — `data/user.go:77-101` — ListWithPage 两次查询不一致**

`ListUsersWithPage` 和 `CountUsers` 是独立查询，之间可能发生写操作，导致分页数据与 total 不匹配（如 total=10 但实际只有 9 条）。

- 建议：用 `Data.Transaction` 包裹两次查询，或接受轻微不一致并在文档中声明。

---

**P1-3 — `data/user.go:64-74` — List 无分页上限**

`ListUsers` 查询无 LIMIT，用户表数据量大时全表加载进内存。

- 影响：数据量大时内存溢出或响应超时。
- 建议：加默认上限（如 1000），或强制要求调用方使用 `ListWithPage`。

---

**P1-4 — `handler/user.go:55-86` — List 单函数承担两种行为**

`page>0 && size>0` 走分页路径，否则走全量路径。边界模糊：`page=1&size=0` 静默回退到全量查询，调用方无感知。两条路径返回不同结构（`*ListUserResponse` vs `[]*UserResponse`）导致接口契约不稳定。

- 建议：拆成两个接口 `GET /users`（全量，加上限）和 `GET /users?page=1&size=20`，或强制分页参数必须同时提供并报 400。

---

**P1-5 — `handler/user.go:27,29,45,101,114` — 内部错误信息泄露给客户端**

```go
return api.InternalError(ctx, err.Error())
```

DB 错误（表名、列名、约束名）直接暴露在 HTTP 响应体中。

- 建议：内部错误统一返回通用消息，错误详情记录到日志：

```go
log.Printf("create user failed: %v", err)
return api.InternalError(ctx, "internal server error")
```

---

**P1-6 — `api/user.go:3-15` — 请求结构体无校验标签**

`CreateUserRequest` 和 `UpdateUserRequest` 无 `binding:"required"` 等验证约束，空 name/email 可直接写入数据库。

- 建议：添加验证标签：

```go
type CreateUserRequest struct {
    Name  string `json:"name"  binding:"required,max=100"`
    Email string `json:"email" binding:"required,email"`
}
```

---

**P1-7 — `internal/data/redis.go`（468行）— 大量未使用的工具代码**

`MGetZSetRange`、`MGetZSetRevRange`、`MGetArrayString`、`ZSetCardResult` 等函数在项目中无任何调用。468 行中实际使用的只有概念上的 `SetString`/`GetString`（`user.go` 中直接用 `redis.Client` 原生调用，未使用这些工具函数）。

- 影响：代码体量虚增，维护者误认为这些是必要抽象；文件名 `redis.go` 与 `data.go` 中的 `NewRedis` 命名冲突，意图不清。
- 建议：移除未使用的函数，或将工具库移至独立包 `pkg/redisutil`，并补充使用示例。

---

### P2：影响可读性或性能

**P2-1 — `data/data.go:32-44` — Redis 连接缺少超时配置**

```go
rdb := redis.NewClient(&redis.Options{
    Addr:     cfg.Addr,
    Password: cfg.Password,
    DB:       cfg.DB,
})
```

无 `DialTimeout`、`ReadTimeout`、`WriteTimeout`、`PoolSize`。Redis 不可用时连接挂起，无超时保护。

- 建议：

```go
redis.NewClient(&redis.Options{
    Addr:        cfg.Addr,
    Password:    cfg.Password,
    DB:          cfg.DB,
    DialTimeout: 3 * time.Second,
    ReadTimeout: 3 * time.Second,
    WriteTimeout: 3 * time.Second,
    PoolSize:    10,
})
```

---

**P2-2 — `internal/server/http.go:13-22` — 中文注释混入英文代码库**

```go
// 创建用户
// 获取用户列表
```

模板项目面向国际化受众，中英混用降低可读性。

- 建议：统一为英文注释，或全部移除（路由已自说明）。

---

**P2-3 — `data/user.go:59` — Redis Set 错误未检查**

```go
r.redis.Set(ctx, cacheKey, data, 5*time.Minute)
```

Set 失败无感知，不影响正确性但影响可观测性。

- 建议：`_ = r.redis.Set(...)` 至少显式标记为有意忽略，或记录 warn 日志。

---

**P2-4 — 无结构化日志**

整个项目仅 `data.go` 使用 `log.Fatal`，业务路径无任何请求级日志（请求进入、错误发生、缓存命中/未命中）。排查问题完全依赖响应码。

- 建议：引入 `log/slog`（Go 1.21 标准库）或 `zap`，在 handler 层记录请求和错误。

---

## 体量热点

| 文件 | 行数 | 是否需要拆分 |
|------|------|-------------|
| `internal/data/redis.go` | 468 | **是** — 大量未使用代码，建议精简或独立包 |
| `test/openapi.go` | 602 | 可接受 — 工具代码，不进生产 |
| `internal/data/model/users.sql.go` | 150 | 否 — 自动生成 |
| `internal/data/user.go` | 124 | 否 |
| `internal/handler/user.go` | 118 | 否，但 List 函数需拆分 |

---

## 建议处理顺序

### 阶段一：P0 稳定性（立即处理）

1. `data/data.go` — `NewDB`/`NewRedis` 改为返回 error，去掉 `log.Fatal`
2. `data/data.go` — 添加 DB 连接池上限配置
3. `handler/user.go:41` — `==` 改为 `errors.Is`
4. `data/user.go:113,122` — Del 错误至少记录日志

### 阶段二：P1 可维护性

5. `data/user.go:58` — 修复 json.Marshal 错误忽略
6. `api/user.go` — 添加 binding 校验标签
7. `handler/user.go` — 内部错误不再透传给客户端，改为日志记录
8. `internal/data/redis.go` — 删除未使用函数或移至独立包

### 阶段三：P2 质量提升

9. `data/data.go` — Redis 添加超时和连接池配置
10. `handler/user.go:List` — 拆分分页与全量接口，或强制参数校验
11. 引入结构化日志（`slog` 或 `zap`）
12. `server/http.go` — 中文注释改为英文
