# 数据与开发环境

## SQLite

需要持久化且用户没有另选时，用 GORM + 官方 SQLite 驱动，依赖选择明确版本。来源：[GORM 数据库连接](https://gorm.io/docs/connecting_to_the_database.html)、[官方驱动](https://github.com/go-gorm/sqlite)、[底层驱动构建要求](https://github.com/mattn/go-sqlite3)。

官方 gorm.io/driver/sqlite 默认使用需要 CGO 的驱动，检查 C 编译器与 CGO_ENABLED。需要无 CGO 或特殊平台时单独评估驱动，不能只设 CGO_ENABLED=0 后声称支持。

数据库路径应可配置；开发与测试使用各自的文件或临时目录，避免写入正式数据。先按单进程需求设置连接和锁等待，WAL / 外键等设置按实际连接方式验证。需要多连接时确保每个连接的相关配置生效。

迁移应可重复执行并有版本记录，已应用步骤不原地改写。AutoMigrate 不能单独证明已有数据升级正确；根据项目需求验证旧数据、事务和失败恢复。初始化阶段不为演示持久化擅自加入固定业务模型。

## 并行任务和容器

每个任务独立 worktree、端口、环境变量、依赖目录、构建输出和数据库。工具二进制可以按版本复用，可变运行状态不得共享。Go 模块缓存置于项目目录之外，防止 go test ./... 把缓存内容当作项目包。

本平台已有 environments/ 开发镜像配方，可在存在时复用；skill 不要求它或 Docker 一定可用。Linked worktree 的 .git 可能指向宿主机绝对路径，容器须保留可解析的 Git 元数据路径，不能通过删除 .git 修复。

容器按宿主机用户写入项目目录；桌面程序还要检查 passwd/group、HOME、DBus 和图形显示条件。默认 UID 下成功不代表其他 UID 已验证。停止或清理自己启动的进程 / 容器，保留用户项目和数据库；临时验证目录与长期项目区分处理。
