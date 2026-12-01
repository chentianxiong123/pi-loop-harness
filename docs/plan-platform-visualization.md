# 计划：Pi Loop 平台可视化

## A1. `.pi` 只读 API

目标：让 Web UI 只读扫描 `.pi/`，复用现有文件安全门，不改账本。

```text
pi/agents/route.ts         扫 .pi/agents/*.md → 角色卡片（frontmatter + body）
pi/skills/route.ts         扫 .pi/skills/{entries,steps} → 步骤面板
pi/extensions/route.ts      列 extension 工具（名称/描述/参数）
pi/runs/route.ts            列 .pi/runs/*.json + 状态统计
pi/runs/[name]/route.ts     单账本详情：stage/tasks/retry/events 时间线
pi/artifacts/route.ts       浏览 plan/spec/tasks/smoke 制品
```

## A2. 可视化页面

```text
/platform           平台总览：agents + skills + extensions + settings
/pipeline           流水线中心：运行列表 + 8 步流程条（当前 stage 高亮）
/pipeline/[name]    单次运行：stage/retry/tasks 表 + events 审计流 + 制品 markdown
```

- 账本用 SSE/轮询刷新
- 页面旁挂在现有 Web UI 上，不动聊天主界面

## A3. Loop 后台编排

保留 Loop 自身需要的 inbox/runner：

```text
.pi/orchestrator/inbox.ts    SQLite inbox 表：queued → running → done/blocked
.pi/orchestrator/runner.ts   常驻轮询 → 跑 0-loop-dispatcher → 回写账本 + inbox
```

不包含知识库入库；知识库已独立到 MemoryNote 仓库。

## 实施顺序

1. A1：`.pi/` 只读 API
2. A2：`/platform`、`/pipeline`、`/pipeline/[name]` 可视化页面
3. A3：inbox + runner 后台闭环
4. 端到端验证

## 验证

- `/platform`、`/pipeline` 正确渲染 `.pi/` 内容与账本
- 提单后 runner 自动跑，账本 stage 正常流转
- 必败用例验证 `BLOCKED`，不伪装完成