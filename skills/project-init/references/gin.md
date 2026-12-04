# Gin 项目初始化

Gin 的官方快速入门使用 Go module 和 Gin 依赖，不要求另一个平台脚手架 CLI。来源：[Gin 快速入门](https://gin-gonic.com/en/docs/quickstart/)、[Go module 管理](https://go.dev/doc/modules/managing-dependencies)、[Vite 初始化](https://vite.dev/guide/)。

## 初始化与结构

先确定是否需要浏览器前端。纯 API 只创建 Go 工程；Web 项目再用 Vite 官方 create-vite 生成 react-ts 前端。

以下为命令形状：先选择兼容的确切版本并展开变量，再执行。project_root 应是仓库外的新目标路径，go_module 是目标项目自己的模块标识。已有项目不重新 mkdir / go mod init。

```sh
mkdir -p "$project_root"
cd "$project_root"
go mod init "$go_module"
go get github.com/gin-gonic/gin@"$gin_version"
# 仅需要浏览器界面时
pnpm dlx create-vite@"$create_vite_version" frontend --template react-ts
pnpm --dir frontend install
```

2026-12-04 的已验证 Gin 基线是 v1.12.0。不要把官方示例中的 go get -u 或 @latest 直接当作无人值守任务的锁定策略；先确定版本，保存 go.mod / go.sum 和前端锁文件。生成器版本与项目 Vite 版本分别记录。

目录随实际功能和上游约定组织：简单工程 main.go 就够，出现对应职责后再使用 cmd/、internal/ 等。不生成一整套空分层，不预置认证、权限或留言业务。HTTP 适配与功能职责分开，功能代码接收 context.Context，避免依赖 *gin.Context。

## 最小接线

- 提供可运行的 HTTP 入口、可配置监听地址和一个真实健康检查路径；开发验证只需绑定本机可用端口。
- Web 模式下，前端使用相对 /api 路径，Vite 开发代理指向实际 API 地址，前后端端口在任务间隔离。需要跨域时再配置明确的允许来源。
- 生产若采用 Go 嵌入静态资源，先生成前端产物再编译 Go；健康检查和错误 API 路径不能落入 SPA 首页。只在选择 SPA 时处理前端路由回退和缺失资源。
- 配置超时、关闭与错误响应以满足实际运行需求；不要为了统一项目形式提前堆中间件。
- 需要持久化时再按[数据与环境](data-and-environment.md)接入 GORM + SQLite。

## 验收

读取 package.json 和实际任务后记录命令，不能假设每个生成器都有名为 typecheck 的脚本。最小检查包括 Go 格式、go vet、go test、前端类型检查 / build（如适用）、实际 Go 二进制构建与启动。

启动真实后端，请求健康检查并核对状态码和 JSON；Web 项目再从真实页面发起一次 API 调用。若有数据库，用临时文件验证写入 / 读取和重启持久化，不写入用户现有数据库。验收失败按具体层定位，不把 HTTP 连通当作完整界面验收。

文档记录开发与交付分别如何启动、产物位置、实际端口和已验证范围；项目 Git 历史由目标项目拥有，平台不替它创建远端。
