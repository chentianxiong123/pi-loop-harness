# 任务开发镜像

公共镜像固定 Go 1.26.11、Node 22.21.1、pnpm 10.8.0，提供 Git、Make、C 编译环境和 Python 3。桌面派生镜像增加 GTK 3、WebKitGTK 4.1、托盘开发包和 Xvfb 工具。

```sh
scripts/dev-image.sh gin
scripts/dev-image.sh wails
```

Node 分发包的 SHA-256 固定为官方校验和。默认从 nodejs.org 获取；网络需要时可指定同内容镜像，校验步骤不变：

```sh
APT_MIRROR=https://mirrors.aliyun.com \
NODE_DOWNLOAD_BASE=https://registry.npmmirror.com/-/binary/node \
NPM_REGISTRY=https://registry.npmmirror.com scripts/dev-image.sh wails
```

pnpm 通过 npm 按固定版本安装到镜像，运行时直接调用，避免依赖每个任务的 Corepack 下载缓存。APT_MIRROR、NODE_DOWNLOAD_BASE、NPM_REGISTRY 只改变构建时的下载来源。

支持配方中的 Linux amd64 / arm64 工具链；实际已验证的平台记录在开发进度文档。开发镜像不是应用最终交付镜像。

模板自带 compose.yaml、.env.example 和 make container-up / container-down。每个任务设置独立 COMPOSE_PROJECT_NAME、端口和 worktree。启动命令会在 worktree 相邻位置创建独立工具缓存，避免 Go 把它扫描成项目包；容器按 LOCAL_UID / LOCAL_GID 运行，源代码、依赖目录和数据库均属于对应工作区。

运行时下载依赖可通过 GOPROXY 和 NPM_CONFIG_REGISTRY 指定来源；它们与上面的镜像构建变量分别配置。Wails Linux 原生窗口在默认 UID/GID 1000 下验证通过；镜像为该用户提供 passwd/group 记录与可写 HOME。其他 UID/GID 的原生运行尚未验证，可能需要补充对应用户记录。

本机 packageManager 和锁文件声明工具版本。镜像标签固定工具版本，系统包仍来自基础发行版的 apt 仓库；本轮不宣称已达到逐字节可复现构建。
