# AGENTS.md — pi-loop-harness（自主开发平台）

## 平台定位与初始化边界（2026-12-04）

- 本项目以 pi、dsh 等 agent 为执行基座，目标是长期自主开发、人类接收必要通知并验收。核心工作是任务状态、验证、失败恢复和避免无效循环。
- 知识库、参考库、前端克隆和多 agent 协作为执行闭环提供能力；已有独立组件不要求复制进本仓库。
- 不要求自建 CLI，也不要求所有目标项目从自有模板创建。agent 可调用固定版本的上游工具初始化项目；平台负责记录来源、环境和验收结果。
- 不发行自有 Gin / Wails 模板；两个人工创建的 GitHub 模板仓库已删除，自有模板创建脚本与清单已移除。技术选型仍可使用，按上游工具初始化项目。仓库名称和目录重组尚未实施。
- 最新讨论见[平台定位与初始化边界](docs/2026-12-04-平台定位与初始化边界.md)。

## 项目初始化 skill

- [project-init](skills/project-init/SKILL.md) 只识别用户要初始化的项目类型并分流；[Gin 专项说明书](skills/gin-project-init/SKILL.md) 与 [Wails 3 专项说明书](skills/wails3-project-init/SKILL.md) 可分别直接调用。
- 专项 skill 调用上游工具生成目标工程；agent 补齐 README、AGENTS、开发说明和初始化验收记录。源码结构按目标需求确定，不强制沿用旧 business / infra / glue。
- 调用方式、调查来源和实测范围见[项目初始化 skill 说明](docs/2026-12-04-项目初始化skill.md)。

## 技术选型与保留工作流

- 开发理念、已定选型与迁移计划见 [开发决策文档](docs/2026-12-03-pi-loop-harness-开发理念与模板选型.md)，文档入口见 [docs/README.md](docs/README.md)。
- 优先技术选型：Gin Web／服务端、Wails 3 桌面客户端；共同默认 React + TypeScript + Vite、GORM + SQLite。
- 项目由 agent 按[上游初始化说明](templates/README.md)创建，不依赖同级模板仓库。
- 当前 `framework/` 保留旧 `net/http` + 直接 SQL 示例与现有流程。开发镜像配方见 [environments/](environments/README.md)。
- `framework/RULES.md` 描述当前实现约束；模板迁移时同步更新。旧三层目录、每函数一文件等研究约定不自动成为新模板的固定要求。
- 当前流程文件实际位于 `framework/.pi/`；下文 `.pi/` 路径按目标工程目录理解。

以下说明描述保留在 `framework/` 中的旧工作流；尚未整体接入任意目标项目。克隆后，把 Pi 的项目目录指向目标工程。
`framework/` 的 React + Go + SQLite 骨架是你的业务代码起点；`.pi/` 里的
skills + 扩展是开发流程层，随仓库就位，信任一次后用 `/skill:name` 直接调用。

## 开发流程（8 步；总入口是 0-loop-dispatcher，bug 入口是 bug-triage）

> **skill 分层**：`.pi/skills/entries/` = 人类直接触发的入口（model 可见）；
> `.pi/skills/steps/` = AI 内部环节（`disable-model-invocation: true`，只由入口编排显式 `/skill:` 调用，模型不会自行乱调）。

| # | skill | 位置 | 环节 | 产出 |
|---|---|---|---|---|
| 0 | `/0-loop-dispatcher` | entries | **总入口/编排** | 驱动全部环节 + 回归回退 + 断点续跑 |
| 1 | `/1-plan-alignment` | steps | 审问 | `.pi/plan/<name>.md`（frozen）+ 账本 |
| 2 | `/2-explore` | steps | 探索可行性 | `.pi/feasibility/<name>.md` 或 `INFEASIBLE`→回归 1 |
| 3 | `/3-spec-review` | steps | 审查 | `.pi/spec/<name>.md`（frozen） |
| — | `/task-slice` | steps | 切片+契约 | `.pi/tasks/<name>.md` + `glue/interfaces/**`（只读） |
| 4 | `/4-implement` | steps | 实施代码 | 每任务一个实现分支 + 自测 |
| 5 | `/5-retest` | steps | 复测 | `VERDICT: PASS/FAIL`（另一个 agent） |
| 6 | `/6-merge` | steps | 合并 | 并入主线 |
| 7 | `/7-smoke` | steps | 联调回归 | 起服务冒烟 + `.pi/smoke/<name>.md` + 补测试 |
| B | `/bug-triage` | entries | **bug 入口** | 症状→复现→根因→修复→回归→合并→冒烟 |

## 怎么开始

- 新功能：对 Pi 说 `用 0-loop-dispatcher 开发 <功能>`。
- 修 bug：对 Pi 说 `用 bug-triage 修 <症状>`。

会走 审问→探索→审查→切片→实施→复测→合并→冒烟；关键抉择点用 question 问你，
不可行/复测不过/冒烟不过会自动回退；次数超限 `BLOCKED` 停下交人。

## run-state 账本（状态唯一源）

- 路径 `.pi/runs/<name>.json`（已 gitignore）；schema 单一源 `.pi/skills/entries/0-loop-dispatcher/references/run-state.md`。
- 每个环节读账本确认 stage、结束时更新 stage/retry/tasks/events。
- **断点续跑**：说"继续 <name>"，从账本 stage 处继续，重试计数不凭记忆。
- 会话丢了不怕：plan/feasibility/spec/tasks/smoke 与账本都在磁盘，接得上。

## 物理层（无需自己写）

- **subagent 扩展**：`.pi/extensions/subagent/`，提供 `subagent` 工具（single/parallel/chain），每个子 agent 是隔离的 pi 子进程；派发时写入 `PI_SUBAGENT_ROLE=<agent>` 环境变量，并从子 agent 末行 JSON 抽取 `[structured]` 输出。
- **question 扩展**：`.pi/extensions/question.ts`，交互式选择/确认。
- **角色定义**：`.pi/agents/{investigator,implementer,reviewer}.md`。

## 硬约束扩展（机制级，不靠约定）

这些把 skill/agent.md 里的"软约束"变成扩展层硬拦截：

| 扩展 | 提供的工具 | 硬约束 |
|---|---|---|
| `pi-permissions.ts` | (事件拦截) | 角色权限门：reviewer/investigator 只读禁写；implementer 只许写 `.worktrees/`；`glue/interfaces/**` 与 `.pi/plan|spec|tasks|smoke/` 任何角色禁改（契约/冻结锚）；禁破坏性 git（push/rebase/merge…） |
| `pi-runstate.ts` | `runstate_get` / `runstate_update` / `runstate_create` | 账本 schema 校验 + stage 防跳步（expectStage）+ 审计事件 |
| `pi-permissions` 注入 | `PI_SUBAGENT_ROLE` | 子 agent 自动带角色，进入对应权限模式 |

**分工**：`pi-permissions` 管"能不能做"，`pi-runstate` 管"做没做对/到哪一步"，`subagent` 管"谁去做、结构化成不成"。三者合起来把流程从"文本约定"升级成"机制约束"。
- 单测：`.pi/extensions/__tests__/pi-permissions.test.ts`（`bun test` 跑）

## 约定

- 旧 `framework/` 示例使用端口 8100、business/infra/glue；这些约定不约束独立模板。旧流程契约在 `glue/interfaces/`（task-slice 生成，**冻结只读**）。
- **当前实现规则**：`framework/RULES.md`。所有写代码的 Agent/skill（investigator/implementer/reviewer、环节 2–7）动手前必须先读它。跨模板选型与迁移方向见上文开发决策文档；实现迁移时同步维护规则与使用说明。
- `.worktrees/` 是 implementer 临时工作树，已被 gitignore。
- 制品目录：`.pi/plan/` `.pi/feasibility/` `.pi/spec/` `.pi/tasks/` `.pi/smoke/`。账本在 `.pi/runs/`（gitignore）。
- 信任：首次 `pi` 在仓库内运行会请求信任项目文件（或加 `-a` 一次），之后自动加载 `.pi/`。
