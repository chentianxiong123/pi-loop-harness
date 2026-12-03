---
name: 7-smoke
disable-model-invocation: true
description: "（环节7）最终联调回归：合并后构建前端与 Go 服务，调用 JSON API 冒烟，对照原始需求逐条验收并写 .pi/smoke/<name>.md。"
allowed-tools: read write bash subagent
---

# 环节7 · 联调回归（真正跑起来）

合并到主线之后，把 React 前端、Go API 和 SQLite 一起真正跑起来验证，并补一组测试留证。

## 回归（前置，必须最先做）

读 `.pi/plan/<name>.md` 的 **`Original Request`** + SPEC + `.pi/tasks/<name>.md` + `framework/RULES.md`。
明确验收就是最初需求，不是实现者自述。

## 前置检查

- 账本存在，`stage: merge`（或至少全部 `retested`）。
- `cd framework && make frontend-typecheck && make frontend-build && make build` 全部通过。
- 使用临时 `HARNESSD_DB`，不要污染仓库默认数据。

## 工作流

1. 回归 + 前置检查。
2. **起服务冒烟**（framework 目录）：
   ```bash
   tmpdir=$(mktemp -d /tmp/framework-smoke.XXXXXX)
   HARNESSD_DB="$tmpdir/app.db" ./bin/harnessd &
   pid=$!
   trap 'kill "$pid" 2>/dev/null || true; rm -rf "$tmpdir"' EXIT
   for attempt in $(seq 1 30); do
     curl -fsS localhost:8100/api/greet >/dev/null && break
     sleep 0.2
   done
   curl -fsS localhost:8100/api/greet
   curl -fsS -X POST localhost:8100/api/greet
   curl -fsS localhost:8100/api/count
   curl -fsS localhost:8100/api/messages
   curl -fsS localhost:8100/
   kill "$pid"
   wait "$pid" 2>/dev/null || true
   trap - EXIT
   rm -rf "$tmpdir"
   ```
3. **逐条验收**：拿最初需求和 SPEC 的每条 Acceptance Criterion，调用对应 JSON API 或检查 React 页面，记录可观察证据。
4. **前端行为**：API 用 curl 验证；页面交互用独立浏览器或前端测试验证，不把 curl 没有执行浏览器 JavaScript 误判为失败。
5. **补一组测试**：为本次 feature 补 `*_test.go` 或前端测试，保证 `go test ./...` 和相关前端检查全绿。
6. 写 `.pi/smoke/<name>.md`：验收证据表（最初需求条目 × 可观测证据 × 测试名）+ API 输出片段 + 页面验证说明。
7. `runstate_update`（stage=smoke, event=SMOKE）。
8. 确认所有后台服务已结束，不留僵尸。

## 判结果

- 全部通过 → 末行：`RESULT: SMOKE_PASS`
- 任一红了 → 末行：`RESULT: SMOKE_FAIL reason=<...>`，回环节4修复 → 重走 4→5→6→7（循环上限 1 轮，超限 BLOCKED）。

## 铁律

- 冒烟必须真实构建、真实起服务、真实调用 API；不许“我确信没问题”。
- 补的测试必须真实跑过，不算口头。
- 结束必须把起的后台进程杀掉，不留僵尸。
