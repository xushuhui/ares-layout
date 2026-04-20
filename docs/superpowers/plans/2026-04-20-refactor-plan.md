# Ares Layout Refactor Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 修复当前代码中的高风险一致性问题（OpenAPI 错配、错误处理不可控、响应契约不一致、测试覆盖薄弱），在不改业务功能前提下提升可维护性与可验证性。  

**Architecture:** 以“契约优先 + 最小改动”为原则，先收敛 OpenAPI 生成链路与 Handler 输出契约，再处理基础设施层错误传播，最后补齐关键回归测试，形成可持续重构基线。  

**Tech Stack:** Go, ares, sqlc, redis, yaml.v3, testing

---

## 问题清单（当前代码）

1. OpenAPI 生成结果与真实 API 类型不一致：`openapi.yaml` 引用了不存在的 `CreateReply/ListReply/GetReply/...`（`openapi.yaml:15,42,64,97,118`），但 `api/user.go` 真实类型为 `*Response`。  
2. OpenAPI 路径遗漏 `/api` 前缀：`internal/server/http.go` 使用 `app.Group("/api")`，但 `test/openapi.go` 只解析子路由，导致文档路径与运行时不一致。  
3. OpenAPI 生成器忽略关键错误：`yaml.Marshal`、`os.WriteFile`、`parser.ParseFile` 均有错误被丢弃（`test/openapi.go:109-110,132,207`），失败时可能静默产出错误文档。  
4. OpenAPI 参数推断逻辑含历史遗留硬编码：`needsIdQueryParameter` 使用 `/help`、`/expert` 等无关路径（`test/openapi.go:490-511`），与当前用户系统无关，容易误导后续扩展。  
5. 列表接口响应契约不统一：分页分支返回 `ListUserResponse`，非分页分支直接返回 `[]*UserResponse`（`internal/handler/user.go:59-87`），增加客户端兼容成本。  
6. 基础设施层直接 `log.Fatal`：`LoadBootstrap`、`NewDB`、`NewRedis` 在库层直接终止进程（`internal/conf/config.go:30-41`, `internal/data/data.go:19-43`），不利于测试与复用。  
7. 数据层缓存写入错误被忽略：`json.Marshal`、`redis.Set/Del` 错误未处理（`internal/data/user.go:58-59,113,122`），会掩盖缓存一致性问题。  
8. 自动化测试覆盖不足：目前只有 OpenAPI 生成测试与 make 初始化守卫（`test/openapi_test.go`, `test/make_init_test.go`），缺少 handler/biz/data 的行为测试。

---

### Task 1: 收敛 OpenAPI 生成契约（命名与路径）

**Files:**
- Modify: `test/openapi.go`
- Modify: `test/openapi_test.go`
- Test: `test/openapi_contract_test.go` (new)

- [ ] **Step 1: 写失败测试（OpenAPI 组件引用完整性）**
在 `test/openapi_contract_test.go` 增加用例：解析生成后的 `openapi.yaml`，断言 `paths.*.*.responses/requestBody` 中所有 `$ref` 都存在于 `components.schemas`。  

- [ ] **Step 2: 运行测试并确认 RED**
Run: `go test ./test -run TestOpenAPIRefsExist -count=1 -timeout=60s`  
Expected: FAIL，提示存在未定义 schema（如 `CreateReply`）。

- [ ] **Step 3: 最小实现修复**
在 `test/openapi.go` 调整请求/响应 schema 推断逻辑，改为根据 `api/*.go` 已解析出的真实结构体名进行匹配，移除 `handler + "Reply"` 这类脆弱规则；补齐 `/api` 路径前缀处理。  

- [ ] **Step 4: 运行测试并确认 GREEN**
Run: `go test ./test -run TestOpenAPIRefsExist -count=1 -timeout=60s`  
Expected: PASS。

- [ ] **Step 5: 回归生成验证**
Run: `go test ./test -run TestGenerateOpenAPI -count=1 -timeout=60s`  
Expected: PASS，且 `openapi.yaml` 中路径为 `/api/users`、`/api/users/{id}`。


### Task 2: OpenAPI 生成器错误传播与遗留逻辑清理

**Files:**
- Modify: `test/openapi.go`
- Modify: `test/openapi_test.go`
- Test: `test/openapi_error_test.go` (new)

- [ ] **Step 1: 写失败测试（错误可观测）**
新增测试：传入非法目录/不可写输出路径，断言 `GenerateOpenAPI` 返回错误而非静默成功。  

- [ ] **Step 2: 运行测试并确认 RED**
Run: `go test ./test -run TestGenerateOpenAPIReturnsError -count=1 -timeout=60s`  
Expected: FAIL（当前无 error 返回）。  

- [ ] **Step 3: 最小实现修复**
将 `GenerateOpenAPI`、`parseRoutes*`、`parseSchemas` 改为显式 `(..., error)`；处理 `yaml.Marshal`、`os.WriteFile`、`parser.ParseFile`、`filepath.Walk` 错误；删除 `needsIdQueryParameter` 的无关业务硬编码。  

- [ ] **Step 4: 运行测试并确认 GREEN**
Run: `go test ./test -run TestGenerateOpenAPIReturnsError -count=1 -timeout=60s`  
Expected: PASS。  

- [ ] **Step 5: 全量 test 包验证**
Run: `go test ./test -count=1 -timeout=60s`  
Expected: PASS。


### Task 3: 统一用户列表接口响应契约

**Files:**
- Modify: `internal/handler/user.go`
- Modify: `api/user.go`（若需新增兼容字段）
- Test: `internal/handler/user_handler_test.go` (new)

- [ ] **Step 1: 写失败测试（分页/非分页返回结构一致）**
新增 handler 单测，分别覆盖带分页参数和不带分页参数场景，期望都返回 `ListUserResponse`。  

- [ ] **Step 2: 运行测试并确认 RED**
Run: `go test ./internal/handler -run TestUserListResponseShape -count=1 -timeout=60s`  
Expected: FAIL（当前非分页为数组）。  

- [ ] **Step 3: 最小实现修复**
调整 `UserHandler.List`，两条分支统一返回 `api.ListUserResponse{Total, List}`；必要时补充 `Total` 语义注释（例如非分页时返回全量计数）。  

- [ ] **Step 4: 运行测试并确认 GREEN**
Run: `go test ./internal/handler -run TestUserListResponseShape -count=1 -timeout=60s`  
Expected: PASS。  

- [ ] **Step 5: OpenAPI 对齐校验**
Run: `go test ./test -run TestGenerateOpenAPI -count=1 -timeout=60s`  
Expected: PASS，`/api/users GET 200` 指向 `ListUserResponse`。


### Task 4: 配置与数据初始化改造为“返回错误，不直接退出进程”

**Files:**
- Modify: `internal/conf/config.go`
- Modify: `internal/data/data.go`
- Modify: `main.go`
- Test: `internal/conf/config_test.go` (new)
- Test: `internal/data/data_test.go` (new, 使用 mock/无网络路径)

- [ ] **Step 1: 写失败测试（可测试的错误路径）**
新增测试验证：配置文件不存在/格式错误时返回 error；数据库和 Redis 初始化失败时返回 error。  

- [ ] **Step 2: 运行测试并确认 RED**
Run: `go test ./internal/conf ./internal/data -count=1 -timeout=60s`  
Expected: FAIL（当前使用 `log.Fatal`）。  

- [ ] **Step 3: 最小实现修复**
将 `LoadBootstrap`, `NewDB`, `NewRedis` 改为返回 `(value, error)`；由 `main.go` 统一决定 `log.Fatal`。  
顺带将 `Transaction` 改为 `BeginTx(ctx, nil)` 以传播调用上下文。  

- [ ] **Step 4: 运行测试并确认 GREEN**
Run: `go test ./internal/conf ./internal/data -count=1 -timeout=60s`  
Expected: PASS。  

- [ ] **Step 5: 全量编译验证**
Run: `go test ./... -count=1 -timeout=60s`  
Expected: PASS。


### Task 5: 缓存层错误处理与可观测性增强

**Files:**
- Modify: `internal/data/user.go`
- Test: `internal/data/user_repo_test.go` (new)

- [ ] **Step 1: 写失败测试（缓存异常不影响主流程且可观测）**
新增测试场景：`json.Marshal`/`redis.Set`/`redis.Del` 失败时，数据库主流程仍成功，且产生可断言的日志或指标调用。  

- [ ] **Step 2: 运行测试并确认 RED**
Run: `go test ./internal/data -run TestUserRepoCacheErrorHandling -count=1 -timeout=60s`  
Expected: FAIL（当前吞错）。  

- [ ] **Step 3: 最小实现修复**
为缓存写/删增加错误处理策略：记录告警并继续返回业务成功（不影响主链路）；必要时抽象轻量 logger 接口便于单测。  

- [ ] **Step 4: 运行测试并确认 GREEN**
Run: `go test ./internal/data -run TestUserRepoCacheErrorHandling -count=1 -timeout=60s`  
Expected: PASS。  

- [ ] **Step 5: 全量验证**
Run: `go test ./... -count=1 -timeout=60s`  
Expected: PASS。

---

## 执行顺序与里程碑

1. M1（高风险契约问题）：Task 1 + Task 2  
2. M2（外部接口一致性）：Task 3  
3. M3（稳定性与可测试性）：Task 4 + Task 5  

每完成一个里程碑都执行 `go test ./... -count=1 -timeout=60s` 并单独提交。

---

## 风险与回滚策略

1. 风险：OpenAPI 重构可能影响现有文档消费方。  
缓解：先在测试中引入 schema 引用完整性断言，保证结构正确后再更新产物。  

2. 风险：配置/连接初始化签名变更影响注入链路。  
缓解：仅改构造函数签名，`main.go` 一处集中适配，避免扩散。  

3. 风险：列表响应统一后可能影响前端解析。  
缓解：在发布说明中声明响应变更；如需灰度，可短期保留兼容字段并标记废弃。

---

## 完成定义（Definition of Done）

1. `go test ./... -count=1 -timeout=60s` 通过。  
2. `openapi.yaml` 的所有 `$ref` 在 `components.schemas` 中可解析。  
3. `/api/users` 列表接口在分页与非分页场景下返回同一响应结构。  
4. 配置、DB、Redis 初始化路径不再在库层调用 `log.Fatal`。  
5. 缓存读写失败具备可观测记录，不再静默吞错。  
