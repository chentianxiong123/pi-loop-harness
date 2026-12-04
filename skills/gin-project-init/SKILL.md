---
name: gin-project-init
description: 按 Gin 项目说明书创建或接入 Go HTTP 服务、API 和可选 Web 前端，并完成可复现的构建、接口与数据验收。适用于用户指定 Gin 或目标为 Web/API 的任务。
---

# Gin 项目初始化说明书

使用 Go module 与上游 Gin 依赖创建服务端工程。Gin 没有必须采用的平台脚手架 CLI；目录和接线按产品需要逐步形成，不复制平台应用源码模板。用户指定其他技术时服从用户选择。

## 1. 确认项目边界

- 确认是新项目还是已有项目、目标路径、Go module 路径、产品用途、是否需要浏览器 UI、是否需要持久化、部署平台和本轮验收范围。上下文已给出的信息不重复提问。
- Web/API 任务默认走 Gin；纯 API 不添加前端。需要网页时默认 React + TypeScript + Vite；只有明确需要持久化时才默认 GORM + SQLite。
- 新项目放在平台仓库之外，不在已有 Git 仓库内创建嵌套仓库。已有工程不覆盖、不重新 go mod init，先读 README、AGENTS、go.mod、路由入口和实际运行命令。
- 初始化授权只覆盖用户请求的工程范围，不据此新建 GitHub 仓库、推送、发布或修改全局系统配置。

## 2. 预检和版本选择

1. 确认目标目录、磁盘状态和 Git 边界；确定合法且稳定的 Go module 路径。创建前检查目标是否已存在，禁止清空已有目录。
2. 记录 Go、Node（如需前端）、pnpm/npm、生成器和目标平台版本。优先使用项目约定或环境已有版本；未知兼容性时查官方文档或对应 tag。选定后使用确切版本，不留 latest、@* 或尚未展开的变量。
3. Gin 官方快速入门使用 Go module 与 Gin 依赖：[Gin quickstart](https://gin-gonic.com/en/docs/quickstart/)。Go 模块命令见[官方文档](https://go.dev/doc/modules/managing-dependencies)。需要 UI 时查看[Vite 官方指南](https://vite.dev/guide/)，确认 Node、create-vite 和 Vite 的版本兼容性。
4. 先把技术选型、版本、验收目标和目标路径记到初始化记录，再执行生成和依赖安装。

## 3. 创建 Go 服务

新工程的命令形状如下。执行前将变量替换成已经确认的具体值；module path 是此目标项目自己的标识。

    mkdir -p "$project_root"
    cd "$project_root"
    go mod init "$go_module"
    go get github.com/gin-gonic/gin@"$gin_version"

$gin_version 必须是选定的明确版本。2026-12-04 实测过 Gin v1.12.0，作为参考基线而非强制版本。保留 go.mod、go.sum；不要把官方示例的 go get -u 当作无人值守版本策略。

按项目规模选择最小结构：小服务可以从 main.go 开始；有实际边界后再引入 cmd/、internal/、配置和路由包。不要预先创建空分层、业务 demo、认证、权限或多层接口。HTTP 适配可依赖 *gin.Context；领域逻辑如果需要独立测试或复用，使用 Go 类型和 context.Context，避免无理由把 Gin 类型传遍全项目。

至少提供：

- 可配置的监听地址，开发时绑定指定的本机端口。并行 worktree 使用独立端口。
- 一个真实健康检查路由，响应有稳定状态码和 JSON 形状。
- 合适的请求体校验和错误响应；只在实际需求出现时加中间件。
- 服务停止和超时策略按部署方式补齐；长连接、后台任务等有需求时再展开。

## 4. 按需创建浏览器前端

只有需要 Web UI 时才创建。使用已选定的 create-vite 版本，不用未锁定的 latest：

    pnpm dlx create-vite@"$create_vite_version" frontend --template react-ts
    pnpm --dir frontend install

记录 create-vite 版本、React / TypeScript / Vite 实际版本、包管理器版本以及前端锁文件。首次安装产生锁文件；后续 CI/验收用该包管理器的 frozen/immutable lockfile 模式。读取真实 package.json scripts，不假设存在 typecheck。

前端 API 使用相对 /api 路径。开发代理指向实际 Go 地址，配置端口冲突立即失败；前后端端口从任务环境确定。生产可选择 Go embed 静态资源，但须先构建前端并保证 API、健康检查、静态资源 404 与 SPA fallback 的路由优先级正确。不要为了“统一模板”强行选择 embed；开发代理或独立部署均可按目标需要选用。

## 5. 按需接入 GORM + SQLite

没有持久化需求时不加 ORM 或数据库。需要本地持久化且用户没有另选时，读取[数据与环境约定](../project-init/references/data-and-environment.md)，选定明确的 gorm.io/gorm、gorm.io/driver/sqlite 版本，并将 SQLite 文件位置配置化。

检查 CGO 与 C 编译器要求；为测试使用临时数据库，不能碰用户已有数据。迁移必须可重复并有版本/恢复记录。仅有 AutoMigrate 成功或启动成功不算数据升级验收。

## 6. 检查、运行和真实验收

根据项目的实际依赖和目标平台执行适用项；记录命令和观察到的结果：

    gofmt -w <changed-go-files>
    go vet ./...
    go test ./...
    go build ./...
    pnpm --dir frontend run <actual-typecheck-script>
    pnpm --dir frontend run build

若生成器没有独立类型检查脚本，应运行真实构建，不要虚构命令。然后启动编译得到的真实服务进程，请求健康检查并检查状态码和 JSON。带 Web UI 时从真实浏览器加载页面，并完成一次页面到 Go API 的交互；只有 API 连通不代表 UI 验收通过。接入数据库时验证写入、读取，并重启进程后验证持久化。临时端口和数据库必须在隔离目录内。

失败时按 Go、前端、网络、数据库或平台依赖定位，不因一次环境故障擅自换栈。相同条件、无新证据的相同失败连续两次后停止该路径，标记 BLOCKED 并记录失败、已试办法和恢复条件，不无限重装或循环重跑。

## 7. 项目文档与交接

按[项目文档结构](../project-init/references/project-docs.md)更新 README、AGENTS、开发与初始化记录；已有等价文件就更新而不复制一份。记录版本、生成命令、依赖锁文件、配置和端口、实际验证命令及 PASS / FAIL / NOT_RUN，写出总体 IN_PROGRESS / READY / BLOCKED 和下一步。不要把机器私有路径、密钥或临时验收数据库写进项目。

## 官方资料

- [Gin Quickstart](https://gin-gonic.com/en/docs/quickstart/)
- [Go modules](https://go.dev/doc/modules/managing-dependencies)
- [Vite Guide](https://vite.dev/guide/)
- [GORM SQLite driver](https://github.com/go-gorm/sqlite)（仅选择 SQLite 时）
