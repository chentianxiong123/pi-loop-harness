# framework — React + Go + SQLite 应用模板

> 状态（2026-12-03）：本文描述保留的旧 `net/http` + 直接 SQL 示例。Gin / Wails 3 新模板已在同级独立仓库搭建，GORM + SQLite 用于新模板，入口见[模板清单](../templates/README.md)。现有开发流程仍在本目录 `.pi/`；下文“不预装 ORM”等约束只适用于旧示例。项目理念见[开发决策](../docs/2026-12-03-pi-loop-harness-开发理念与模板选型.md)。

这是被 `.pi/` 开发流程监管的目标工程模板，不是 DSH Loop 平台本身。
默认技术栈固定为 **React + TypeScript + Vite、Go、SQLite**：前端负责交互，Go 提供 HTTP/JSON API 与业务组装，SQLite 提供轻量持久化。

## 结构

```
framework/
├── frontend/                 React + TypeScript + Vite 前端
│   ├── src/                  页面、组件、API 调用与样式
│   └── vite.config.ts        开发代理与 Go 静态资源输出配置
├── business/                 业务规则（纯 Go 函数）
│   ├── hello/                问候示例
│   └── msgwall/              留言板校验与展示形状
├── infra/                    基础设施
│   ├── data/                 SQLite 连接、迁移、读写
│   └── web/                  embed React 构建产物并提供静态文件
├── glue/                     组装层
│   ├── interfaces/           冻结契约
│   ├── assembly/             HTTP 路由、中间件、main
│   ├── process/              启停与健康检查脚本
│   └── deploy/               Docker 开发镜像配置
├── spec/                     SPEC 文档指引
└── RULES.md                  本模板的唯一技术规则源
```

## 开发

先安装前端依赖，然后分别运行 Go API 与 Vite：

```bash
make -C framework frontend-install
make -C framework run                 # Go API，默认 :8100
pnpm --dir framework/frontend dev     # React 开发服务器，默认 :5173
```

Vite 默认将 `/api` 代理到 `http://localhost:8100`，端口冲突时可为每个 worktree 设置 `FRAMEWORK_DEV_PORT` 与 `FRAMEWORK_API_TARGET`。前端构建产物写入 `infra/web/public/build/`，由 Go 的 `embed` 嵌入二进制。

```bash
make -C framework frontend-typecheck
make -C framework frontend-build
make -C framework build
make -C framework test
make -C framework vet
```

## 并行开发隔离

每个并行任务使用独立 Git worktree；在各自 worktree 中启动开发容器，可隔离 Go/Node 依赖、容器环境和 SQLite 文件。宿主机端口需要错开。下面示例启动独立 Go 容器，再让 React HMR 代理到该容器：

```bash
COMPOSE_PROJECT_NAME=task-a FRAMEWORK_PORT=18101 docker compose -f glue/deploy/docker-compose.yml up --build
FRAMEWORK_DEV_PORT=5174 FRAMEWORK_API_TARGET=http://localhost:18101 pnpm --dir frontend dev
```

不设置 `FRAMEWORK_PORT` 时使用 8100。每个 worktree 内的 `data/` 是该任务自己的 SQLite 数据，不要让并行任务共享同一数据目录。

## API 示例

```bash
curl http://localhost:8100/api/greet
curl -X POST http://localhost:8100/api/greet
curl http://localhost:8100/api/count
curl http://localhost:8100/api/messages
curl -X POST http://localhost:8100/api/messages \
  -H 'Content-Type: application/json' \
  -d '{"author":"张三","body":"你好"}'
```

## SQLite

默认数据库为 `data/harnessd.db`，可通过 `HARNESSD_DB` 覆盖。每个并行 worktree 或开发容器使用自己的数据文件；不要求共享数据库服务。迁移集中在 `infra/data/migrate.go`，读写使用参数化 SQL。

## 约束

- React 只通过 `/api/*` 与 Go 通信，不把数据库访问逻辑放进前端。
- Go handler 只做协议适配、调用业务与基础设施，不把业务规则塞进路由。
- 业务规则放 `business/`，不依赖 HTTP、SQLite 或 React。
- 不预装 UI 框架、ORM 或通用业务模块；按项目需求增加依赖。
- `glue/interfaces/` 是契约锚点，冻结后由流程管理，不在实现任务中随意改动。
