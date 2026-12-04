---
name: wails3-project-init
description: 按 Wails 3 项目说明书创建或接入跨平台桌面工程，处理官方 CLI、目标平台依赖、React 绑定、构建、窗口与交互验收。适用于用户指定 Wails 3 或桌面应用任务。
---

# Wails 3 项目初始化说明书

使用 Wails 官方 CLI 和目标项目自身的源码。生成器模板名、CLI 参数、前端依赖和原生要求会随版本变化；每次都以实际版本帮助和官方资料核对，不维护 Wails 源码副本。

## 1. 确认产品与平台

- 确认新建或接入已有项目、目标路径、Go module、产品用途、目标操作系统/架构、前端选择、持久化需求和本轮交付边界。已明确的上下文不重复询问。
- 桌面项目默认使用官方 Wails 3；本机 v3.1.0 的 react 模板为 React + TypeScript + Vite。确认所选版本实际提供的模板后再生成，不照搬 Wails 2 命令或旧模板名。
- 用户指定其他 UI 技术时先确认 Wails 版本是否支持，再按该版本流程接入；不因默认值覆盖明确要求。没有 UI 需求或目标平台不被支持时，不强行选择 Wails。
- 新项目应在平台仓库外。目标目录非空时先检查并保留现有内容。已有工程采用接入流程，不能重新 wails3 init 覆盖。不要复制本机应用业务代码、Git 元数据、数据库或绝对路径。
- 初始化不代表用户授权创建远端仓库、推送发布或修改全局系统配置。

## 2. 预检 Wails、Go 和原生依赖

1. 找到当前实际会执行的 wails3 和 go，运行 wails3 version、wails3 init --help、wails3 init -l。检查 CLI 自身 Go build 信息，避免 PATH 指向另一个版本。
2. 根据目标平台查看[官方安装和平台依赖](https://v3.wails.io/getting-started/installation/)与[CLI 说明](https://wails.io/reference/cli)。Linux GTK3/GTK4、Windows、macOS 的 C toolchain、WebView、pkg-config 与标签要求不同；不要机械传 gtk3。Linux GTK 标签可能同时影响 CLI 安装、绑定生成和应用构建。
3. 记录 Go、Wails CLI、Node、包管理器及目标平台依赖版本。优先复用满足项目约束的工具；安装 CLI 时使用选定的明确版本。遇到版本行为疑问，检查对应上游 tag 源码。
4. 明确最终目录、bundle/app 名称、module、前端模板、平台与验收条件，先写初始化记录，再生成工程。

本机在 2026-12-04 验证过 Wails v3.1.0；wails3 位于 ~/go/bin 且不一定在 PATH。这个版本的 -d 是父目录，最终路径由 -d 和 -n 拼接。它的 react 模板包含 TypeScript。上述是可复验参考，不是未来项目强制锁定的版本。

## 3. 使用官方 CLI 生成新项目

先读当前版本完整 help，确认 -n、-d、-t、-mod、skip tidy 等参数含义。v3.1.0 的命令形状：

    wails3 init -n myapp -t react -d /path/to/projects -mod example.com/myapp

在该版本中最终目录是 /path/to/projects/myapp。换版本后重新确认，不据此猜参数；对目标目录做存在性保护。不要传 -git 自动建立 Git/远端。为降低无人值守初始化的网络不确定性，可依据该版本帮助先跳过 tidy，再将 go mod tidy 作为可观察、可恢复的步骤；跳过后必须补跑。避免启动交互式浏览器向导。

## 4. 检查生成工程与开发任务

生成后逐一检查，而不是假定官方模板每版结构相同：

- go.mod 的 Go 与 Wails 依赖版本、CLI 版本、前端 @wailsio/runtime 是否兼容。保留上游默认前端依赖，只有存在实际兼容问题才调整。
- Taskfile.yml、build/Taskfile.yml、目标平台 Taskfile、build/config.yml 中的 build、dev、server、前端包管理器、标签、端口和生成绑定方式。
- frontend/package.json 的真实脚本，锁文件和 packageManager。首次安装生成锁文件；后续使用相同包管理器的 frozen/immutable 模式。若根 Taskfile 会启动前端，也确保它能解析同一包管理器。
- 主窗口和 Go service/bindings 的生成位置、前端实际 import 路径及 embed 目录。默认桌面工程不加 Gin。
- 并行任务的 Wails/Vite 端口与构建输出应独立；数据库如有，数据路径配置化，用户数据放在系统应用数据目录。

不要只修改 vite.config 就假设嵌套 dev/build 任务已继承端口或平台标签。实际解析所有 Taskfile 子任务如何传递 PACKAGE_MANAGER、WAILS_VITE_PORT 和构建标签。

## 5. 生成绑定并构建

先按实际版本的 Taskfile 和 CLI help 执行。v3.1.0、Linux GTK3、pnpm 曾验证过以下命令形状：

    go mod tidy
    pnpm --dir frontend install
    wails3 generate bindings -ts -i -f '-tags=gtk3' -d frontend/bindings
    go vet -tags gtk3 ./...
    go test -tags gtk3 ./...
    wails3 build -tags gtk3 PACKAGE_MANAGER=pnpm

平台标签和包管理器仅适用于匹配环境；替换前先读取上游任务。Wails frontend embed 可能要求 frontend/dist 已存在，优先按上游构建任务顺序生成。不要删除 embed 或业务绑定代码以绕过错误。

检查产物的操作系统、架构、GUI 模式和资源内容。server 模式是独立的 HTTP 验证入口，不能用来替代原生构建。

## 6. 分层验收桌面行为

区分并记录每项证据：

1. **静态与编译：** 真实依赖安装、Go vet/test/build、前端类型检查与 production build。空测试集不能写成业务逻辑测试通过。
2. **server/绑定调用：** 若验证前端至 Go service，在所选版本支持的 server 模式启动真实生成的服务和页面，通过浏览器实际操作并核对 Go 返回值。
3. **原生窗口：** 在目标桌面环境运行最终 GUI 二进制，确认窗口实际创建、页面渲染；至少完成一项真实前端到 Go 的功能调用。Linux headless 可用 Xvfb 与 DBus，但窗口存在只能证明创建成功。
4. **产品目标平台：** Windows、macOS 等分别验证对应原生行为。server 模式、另一操作系统或交叉编译都不能代替目标 OS 验收。
5. **可选交付：** 签名、安装包、自动更新和移动平台不默认纳入；用户未要求时明确标为 NOT_RUN，而非扩展范围。

原生显示、DBus、WebView 或签名环境不可用时，保留 IN_PROGRESS/BLOCKED 并记录确切缺项。不要把一个层级的 PASS 推断成整个桌面产品通过。

## 7. 接入已有工程与故障恢复

已有项目先读 README、AGENTS、go.mod、Wails 配置、Taskfile、前端锁文件、平台特定代码和运行记录。只补真实缺项；保留已有用户数据、Git、bundle 标识和应用数据路径。确定应用 shell 的既有项目不当作通用模板复制。

定位问题时按 CLI/toolchain、平台原生依赖、Go 绑定/编译、前端包管理、窗口/DBus 和数据路径逐层记录。相同条件且没有新证据的相同失败达到两次后，停止这条尝试，标 BLOCKED，留下日志、已试方案与恢复条件；不无限重装、改标签或重跑。

## 8. 项目文档与交接

使用共享的[项目文档结构](../project-init/references/project-docs.md)创建或更新 README、AGENTS、development 与 initialization 页面。使用 SQLite、开发容器或并行 worktree 时，读取[数据与环境约定](../project-init/references/data-and-environment.md)。记录来源/tag、实际版本、生成参数、包管理器、命令、验收证据、未验证平台和下一步。对已有等价文档做更新，不重复维护同一事实。

## 官方资料

- [Wails CLI](https://wails.io/reference/cli)
- [Wails 3 安装与平台依赖](https://v3.wails.io/getting-started/installation/)
- [Wails v3.1.0 源码 tag](https://github.com/wailsapp/wails/tree/v3.1.0/v3)（查阅其他版本时切换到匹配 tag）
