# Pi Web 改动参考（删除前归档）

> `apps/pi-web` 已从本仓库删除。本文只保留对 DSH Loop 有复用价值的部分。
>
> 引入时 upstream 是 `@agegr/pi-web`，主要提供通用 Pi Agent Web UI；本仓库后来加的 Loop 平台化能力才是重点。

## 1. 引入与改动时间线

| 提交 | 时间 | 改动 |
|---|---|---|
| `6badde7` | 2026-09-13 05:21 UTC | 引入 `apps/pi-web`，299 文件，+52,405 行 |
| `e46b54a` | 2026-09-13 09:43 UTC | `.pi` 只读 API + Harness 可视化 + 单项目信任/文件根收窄 |
| `6dcb074` | 2026-09-13 16:13 UTC | 后台 runner + TaskSidebar + 角色卡 + 运行事件流 |
| `c7238c5` | 2026-12-02 | 清理 `HarnessConfig` 中 MemoryNote 结账描述 |

远端后续没有继续改 `apps/pi-web`。

## 2. 最有价值的部分：`.pi` 只读平台 API

这部分把 `.pi/` 的项目状态变成可读 API，适合 DSH Loop Plugin 直接参考。

### 数据来源

```text
.pi/agents/*.md                      角色卡
.pi/skills/entries/*                 Loop 入口 skills
.pi/skills/steps/*                   Loop 环节 skills
.pi/extensions/*                     Loop 扩展
.pi/runs/*.json                      run-state 账本
.pi/plan|spec|tasks|smoke/*          冻结产物
.pi/orchestrator/inbox               后台 inbox
```

### API 面

```text
GET  /api/pi/agents              列出 .pi/agents 角色与 frontmatter
GET  /api/pi/skills              列出入口/步骤 skills
GET  /api/pi/extensions          列出扩展工具元数据
GET  /api/pi/runs                列出 runs + 状态统计
GET  /api/pi/runs/[name]         单个账本详情：stage/tasks/retry/events
GET  /api/pi/artifacts           浏览 plan/spec/tasks/smoke 制品
GET  /api/pi/target              当前项目/目标上下文
GET  /api/pi/inbox               后台收件箱状态
POST /api/pi/actions             触发 Loop 后台动作
```

对应实现文件：

```text
apps/pi-web/app/api/pi/agents/route.ts
apps/pi-web/app/api/pi/skills/route.ts
apps/pi-web/app/api/pi/extensions/route.ts
apps/pi-web/app/api/pi/runs/route.ts
apps/pi-web/app/api/pi/runs/[name]/route.ts
apps/pi-web/app/api/pi/artifacts/route.ts
apps/pi-web/app/api/pi/target/route.ts
apps/pi-web/app/api/pi/inbox/route.ts
apps/pi-web/app/api/pi/actions/route.ts
```

## 3. 平台可视化参考

### HarnessConfig

`components/HarnessConfig.tsx` 定义了 Loop 角色与阶段映射，适合 DSH Loop UI 的角色卡直接复用：

```text
planner        plan
investigator   explore
implementer    implement
reviewer       retest
merger         merge
finish         done
```

阶段线：

```text
plan → explore → spec → tasks → implement → retest → merge → smoke
```

界面视角：

```text
/platform            平台总览
/pipeline            Loop 运行中心
/pipeline/[name]     单次运行账本
```

### TaskSidebar

`components/TaskSidebar.tsx` 是工人实况可视化：

- 当前 run
- 当前 stage
- retry 次数
- tasks 状态
- events 审计流
- blocked / done 高亮

对应事件辅助：

```text
lib/task-sidebar-events.ts
lib/run-name.ts
```

## 4. 后台 runner / inbox 参考

这是 Loop 从“聊天驱动”转向“常驻任务池”的关键原型。

原始结构：

```text
bin/pi-runner.js                 常驻 runner 入口
orchestrator/runner.ts           轮询 inbox，跑 0-loop-dispatcher，回写账本
lib/pi-inbox.ts                  inbox 状态读写
lib/pi-platform.ts               .pi 平台数据读取
lib/pi-context.ts                项目上下文解析
lib/platform-target.ts           目标项目锁定
```

核心闭环：

```text
提交目标/需求
  → inbox: queued
  → runner 取出
  → 执行 0-loop-dispatcher
  → 更新 run-state 账本
  → 产出 plan/spec/tasks/smoke
  → PASS → done
  → FAIL/超限 → blocked
```

DSH Loop 应把这个模式搬进独立 daemon，不要留在 Next.js 进程里。

## 5. 安全相关改动

`e46b54a` 还动过这些文件：

```text
lib/project-trust.ts
lib/settings-navigation.ts
components/AppShell.tsx
components/SessionSidebar.tsx
components/SettingsPanel.tsx
```

其中值得保留的原则：

- 单项目锁定，不允许随意切根目录
- 文件访问根限制
- 项目信任门
- `.pi` 只读扫描，不直接写账本

## 6. 不要复用的部分

以下属于通用 Pi Web UI，DSH Loop 不需要重抄：

```text
Pi session / chat / SSE
terminal
auth / models / providers
plugins / skills 安装管理
file explorer
worktrees / git 面板
push notifications
i18n
```

这些在 DSH 宿主里已有或应由 DSH Plugin 提供。

## 7. DSH Loop 移植结论

保留为设计参考：

```text
.pi 只读扫描 API
角色卡 / stage 映射
TaskSidebar / events inbox
runner → dispatcher → ledger 闭环
项目信任与文件根限制
```

删除的只是 `apps/pi-web` 这套 Next.js 载体，不是这些设计。