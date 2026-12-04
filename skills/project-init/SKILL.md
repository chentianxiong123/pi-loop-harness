---
name: project-init
description: 判断用户要创建哪类项目，并选择对应的初始化 skill。适用于目标类型或初始化路线尚需识别的建项请求；已明确选择 Gin 或 Wails 3 时，直接调用对应专项 skill。
---

# 项目初始化分流

本 skill 负责选对初始化路线，不负责执行 Gin 或 Wails 工程的具体初始化。专项步骤按说明书分别维护在 [Gin 初始化](../gin-project-init/SKILL.md) 和 [Wails 3 初始化](../wails3-project-init/SKILL.md)。

## 识别用户要什么

先读对话、现有项目文件和用户约束，识别：用户要新建还是接入已有项目、产品形态、目标平台，以及用户明确选择的框架或模板。不要仅凭“网站”“客户端”等词覆盖用户已经指定的技术栈。

| 用户目标 | 初始化路线 |
|---|---|
| Web 服务、HTTP API，或用户明确选 Gin | [Gin 项目初始化](../gin-project-init/SKILL.md) |
| 桌面应用，或用户明确选 Wails 3 | [Wails 3 项目初始化](../wails3-project-init/SKILL.md) |
| 需要独立桌面客户端和远程 Web/API 服务 | 分别读取并执行 Gin、Wails 3 两份说明书；不要把服务器框架塞进桌面壳，也不要把两个组件误当成一个模板 |
| 已有项目 | 按其实际技术栈调用对应专项 skill 的“接入已有项目”流程；禁止重新生成覆盖 |
| 目标属于其他平台／框架，或 Gin 与 Wails 都不匹配 | 不套用这两个默认项；依据用户指定方案处理，缺少会影响选型的信息时再问一个明确问题 |

## 分流规则

- 用户已明确说 Gin / Wails 3 或直接调用专项 skill 时，不重复询问，不执行第二次分类。
- 用户只说“帮我初始化项目”时，先结合已有上下文推断 Web/API、桌面或其他形态。证据不足且选择会改变生成结果时，只问最小必要问题；不擅自同时生成两套。
- Web/API 默认建议 Gin；桌面默认建议 Wails 3。它们是按产品形态匹配的独立初始化路线，不是互斥的全平台模板全集。
- React + TypeScript + Vite 只用于需要浏览器界面的项目；GORM + SQLite 只用于确有持久化需求的项目。用户选型优先。
- 识别完成后，明确指出所选 skill 和选择依据，打开对应专项 SKILL.md 并按完整步骤执行；不要把这里当作 Gin / Wails 操作手册。

专项 skill 都使用共同的[项目文档结构与交接记录](references/project-docs.md)；涉及 SQLite、容器或并行 worktree 时，补读[数据与环境约定](references/data-and-environment.md)。目标项目源码随实际需求生成，不复制应用模板仓库，也不强加 business / infra / glue 目录。
