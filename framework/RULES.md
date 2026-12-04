# framework 技术栈规则

> 状态（2026-12-03）：本文件只约束保留的旧 `framework/` 示例。Gin / Wails 3 新模板使用 GORM + SQLite，已放在同级独立仓库，入口见[模板清单](../templates/README.md)，以各自 README 与 AGENTS 为实现规则。旧分层及直接 SQL 约束不应用到新项目。跨模板方向见[开发决策](../docs/2026-12-03-pi-loop-harness-开发理念与模板选型.md)。

本文件是 `framework/` 当前实现的技术规则源，适用范围见上方状态说明。所有 Agent 在调查、规划、实现、复测和冒烟前都必须读取它。

---

## 1. 技术栈

- 前端：React + TypeScript + Vite。
- 后端：Go，优先使用标准库 `net/http`、`encoding/json`、`database/sql`。
- 存储：SQLite，驱动 `modernc.org/sqlite`，不依赖 CGO。
- 数据交换：同源 `/api/*` JSON API；前端不直接访问 SQLite。
- 样式：前端自己的 CSS；模板不预装 UI 组件库。
- 依赖原则：先用标准库和现有依赖；只有需求明确时才增加包。

这套规则定义默认起点，不限制项目在有明确理由时增加组件或替换基础设施。

## 2. 目录边界

| 层 | 目录 | 允许做什么 | 禁止做什么 |
|---|---|---|---|
| 业务 | `business/<domain>/` | 纯 Go 规则、输入校验、领域形状 | HTTP、数据库、前端、全局状态 |
| 基础设施 | `infra/data/` | SQLite 连接、迁移、参数化读写 | 业务判断、HTTP 响应 |
| 基础设施 | `infra/web/` | 嵌入并提供前端构建产物 | 业务逻辑、API 路由 |
| 胶水 | `glue/interfaces/` | 冻结能力契约 | 写实现、绕过 SPEC |
| 胶水 | `glue/assembly/` | 路由、中间件、依赖组装 | 复制业务规则、直接拼 SQL |
| 前端 | `frontend/src/` | 页面、组件、交互、API 客户端 | 访问数据库、依赖 Go 内部包 |

## 3. React / Vite 规则

- 开发入口是 `frontend/src/main.tsx`，页面和组件放 `frontend/src/`。
- API 调用统一使用相对路径 `/api/...`；Vite 默认代理到 Go `:8100`，并行任务可用 `FRAMEWORK_DEV_PORT` 与 `FRAMEWORK_API_TARGET` 配置独立端口。
- 生产构建由 Vite 输出到 `infra/web/public/build/`，Go 用 `embed` 提供同源静态资源。
- 前端类型检查必须通过 `make frontend-typecheck`；构建必须通过 `make frontend-build`。
- 前端只处理展示状态和请求状态；校验、持久化和权限规则由 Go/API 决定。
- 不为了统一而预装 UI 组件库、状态管理库或 API 客户端库。

## 4. Go / JSON API 规则

- 路由统一在 `glue/assembly/http.go` 注册。
- API 使用明确的 HTTP 方法、状态码和 JSON 响应；错误形状为 `{ "error": "..." }`。
- handler 只负责解析请求、调用契约、编码响应；不得把业务规则和 SQL 写进 handler。
- 请求体使用 `encoding/json` 解码并限制大小；SQL 一律参数化，禁止字符串拼接用户输入。
- 业务函数放 `business/`，由同目录 `*_test.go` 覆盖关键规则。
- 中间件保留日志和 panic recovery；新增中间件必须有直接需求。

## 5. SQLite 规则

- 统一通过 `data.Open(ctx, path)` 打开数据库并执行迁移。
- 默认路径 `data/harnessd.db`，环境变量 `HARNESSD_DB` 可覆盖；数据库文件不入库。
- 使用 WAL、busy timeout、外键约束；`SetMaxOpenConns(1)`，避免 SQLite 写锁竞争。
- 建表和结构变更集中在 `infra/data/migrate.go`，迁移必须幂等并按顺序执行。
- 使用 `QueryRowContext`、`QueryContext`、`ExecContext` 并传递请求 context。
- SQLite 适合默认的单实例和并行开发隔离；确有共享多实例写入需求时，再由项目决策升级数据库。

## 6. 构建、测试和开发容器

```bash
make frontend-install
make frontend-typecheck
make frontend-build
go test ./...
go vet ./...
make build
```

Docker 的职责是隔离并行开发环境，每个 worktree 使用唯一 `COMPOSE_PROJECT_NAME`、`FRAMEWORK_PORT`、`FRAMEWORK_DEV_PORT`、`FRAMEWORK_API_TARGET` 和 SQLite 数据目录。模板默认值分别是 Compose 项目 `framework`、Go API 端口 `8100`、Vite 端口 `5173`、API 代理 `http://localhost:8100`。Docker 不是模板技术栈的组成部分，也不替代 Go/React 的本地测试。

## 7. 最小新增功能链路

1. 对齐原始需求与 SPEC。
2. 在 `business/<domain>/` 写纯规则和单测。
3. 如需持久化，在 `infra/data/migrate.go` 加迁移和参数化读写。
4. 在 `glue/interfaces/` 补充冻结契约（由切片阶段完成）。
5. 在 `glue/assembly/http.go` 暴露 JSON API。
6. 在 `frontend/src/` 增加页面或组件，调用 `/api/*`。
7. 运行前端类型检查、前端构建、`go test ./...`、`go vet ./...`，再做 API 冒烟。

---

## 如何维护

技术栈、边界和命令只在本文件维护；`framework/README.md` 只提供面向使用者的结构和示例。若实现与本文件不一致，以本文件为准并修正实现。Agent/skill 只引用本文件，不复制另一份技术细节。
