# 上游项目初始化

当前不维护或发行自有 Gin / Wails 应用模板，也不要求平台 CLI。agent 在平台仓库外创建目标项目，使用上游原生工具初始化，目标项目自行维护源码与 Git 历史。

执行入口是 [project-init skill](../skills/project-init/SKILL.md)：共用初始化、恢复与交接约定，分别按需读取 [Wails 3](../skills/project-init/references/wails3.md)、[Gin](../skills/project-init/references/gin.md)、[数据与环境](../skills/project-init/references/data-and-environment.md)。目标项目的[文档结构](../skills/project-init/references/project-docs.md)仍由 agent 创建并随代码维护。使用与实测记录见[开发文档](../docs/2026-12-04-项目初始化skill.md)。

- Wails：安装明确版本的官方 Wails 3 CLI，使用 wails3 init 选择 React 模板。
- Gin：使用 go mod init 创建模块，添加明确版本的 Gin；前端按需使用 Vite 官方生成器。
- GORM / SQLite：按实际需求加入依赖、迁移和验证，不从平台强制注入业务示例。
- 已有项目：读取项目的构建、测试和运行约定，直接接入开发流程。

实际命令和可用模板以所选版本的上游文档或 CLI 帮助为准。初始化时记录版本、参数和项目命令，并验证安装、构建、测试与运行。平台的重点是环境、任务状态、验证、失败恢复和通知。

2026-12-04 已撤销独立模板仓库方案，删除两个新建的 GitHub 模板仓库，移除模板清单、创建脚本及依赖它们的测试。早期实验见[历史验证记录](../docs/2026-12-03-模板搭建与验证.md)，开发镜像配方继续保留在 [environments/](../environments/README.md)。
