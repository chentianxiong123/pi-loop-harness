# Wails 3 初始化

## 来源与选择

先运行实际可执行文件的 version、init --help、init -l，检查所选版本提供的 React 模板名。不同版本可能使用不同名字；本机 v3.1.0 的 react 模板是 React + TypeScript + Vite，不要照搬 v2 的 wails 命令或旧 react-ts 名称。

官方入口：

- [CLI 命令](https://wails.io/reference/cli)
- [安装与平台依赖](https://v3.wails.io/getting-started/installation/)
- [对应版本源码](https://github.com/wailsapp/wails/tree/v3.1.0/v3)；换版本时检查相同 tag。

## 工具和生成

优先使用已安装且版本匹配的 CLI。Linux 若选 GTK3，CLI 本身的安装也需要对应标签；只有应用构建加标签不足以解决 CLI 的依赖问题。已验证的安装形式：

```sh
# 示例基线，不代表所有项目必须使用此版本或 GTK3
WAILS_VERSION=v3.1.0
go install -tags gtk3 github.com/wailsapp/wails/v3/cmd/wails3@"$WAILS_VERSION"
```

对 GTK4、Windows、macOS 使用所选版本的原生要求；不要机械传 gtk3。检查 PATH、CGO、C 编译器、pkg-config 和目标平台 WebView 依赖。需要新增系统依赖时在任务授权范围内使用合适环境，优先复用现有开发镜像。

v3.1.0 实测中，-d 是父目录，最终路径由 -d 与 -n 拼接。执行前解析目标位置，防止多套一层目录。以下示例的最终工程是 /path/to/projects/myapp：

```sh
wails3 init -n myapp -t react -d /path/to/projects -mod example.com/myapp
```

不要额外使用 -git 来创建或绑定远端。自动化时可根据该版本帮助使用 -skipgomodtidy，把网络依赖安装拆为有日志、可恢复的独立步骤；之后必须补上 go mod tidy。避免启动浏览器初始化向导。

## 检查生成结果

- 检查 go.mod 中 Wails 版本、frontend/package.json 中 @wailsio/runtime 以及 CLI 来源，使用兼容组合。先保留上游能工作的版本，升级前端依赖需要真实兼容性理由。
- 读取 Taskfile.yml、build/Taskfile.yml、目标平台 Taskfile 与 build/config.yml，确认包管理器、构建标签、Vite 端口和开发启动命令，优先通过上游支持的参数配置。
- 包管理器若选 pnpm，先正常安装生成锁文件，再用冻结锁文件模式；不要在首次没有锁文件时直接冻结安装。将实际版本写入 packageManager；根目录也执行包管理器命令时，确保它能解析相同版本。
- 前端通过生成的绑定调用 Go 服务，绑定由匹配版本的 CLI 生成。桌面项目默认不加 Gin。
- 有数据库时把路径作为项目配置，开发任务使用独立路径；发布后的桌面数据使用目标系统应用数据目录。不要把本机已有项目的 HOME、端口或绝对路径复制进去。

## 验证

先以实际 CLI 帮助和生成任务为准组合命令。在 v3.1.0 / Linux GTK3 / pnpm 下验证的命令形状如下，项目没有选择该环境时相应调整：

```sh
go mod tidy
pnpm --dir frontend install
wails3 generate bindings -ts -i -f '-tags=gtk3' -d frontend/bindings
go vet -tags gtk3 ./...
go test -tags gtk3 ./...
wails3 build -tags gtk3 PACKAGE_MANAGER=pnpm
```

默认 app 中的 embed 可能要求 frontend/dist 已存在。先生成绑定和前端产物，或使用上游提供的占位目录；不能靠删除 embed 绕过。

开发模式使用生成的 dev 任务，确认它把选定构建标签、PACKAGE_MANAGER 和 WAILS_VITE_PORT 传到嵌套的构建与前端任务；不能只改 Vite 配置就认定端口隔离生效。

至少验证构建产物、真实窗口创建和一次真实前端到 Go 的调用。server 模式或浏览器测试有助于验证绑定，但不能替代原生窗口。Linux 无物理显示器时可用 Xvfb / dbus-run-session 验证窗口；进一步验证页面渲染和交互才能宣称功能通过。没有可用环境就如实记录未验证，不把 server 构建当作桌面验收。Windows / macOS 的原生行为分别验收；移动端、签名、打包不默认扩展到本次任务。

## 本机参考的边界

2026-12-04 查看过 ~/go/bin/wails3：v3.1.0，构建信息含 gtk3、CGO_ENABLED=1。它不在当前 shell 的 PATH，需先定位可执行文件；Go 也可能需要补 PATH。

本机 /mnt/shared/my-project/mymusic/wails3 与 /mnt/shared/my-project/mycast/wails3 是应用壳，不是通用初始化模板：它们使用项目专属 Go module / replace、已有后端、HTMX / HTTP 页面及各自 SQLite 驱动。可参考实际的平台构建和生命周期处理，不把这些业务选择、移动端补丁或绝对路径写成新项目默认。路径仅是调查来源，skill 的执行不依赖它们存在。
