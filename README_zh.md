# pi-loop-harness

Pi Loop 二开基座：`.pi/` 开发流程层 + Go 应用框架模板。

## 仓库内容

- `framework/` — Go / htmx / SQLite 应用模板
- `framework/.pi/` — Loop skills、agents、run-state 账本、权限门、subagent 工具
- `docs/` — 架构、流程，以及 pi-web 删除后保留的设计参考
- `docs/pi-web-reference.md` — 删除 `apps/pi-web` 前保留的 Loop 可视化/runner 设计

## 快速开始

```bash
make -C framework build
make -C framework test
make -C framework run
```

开发流程由 `.pi` skills 驱动：

- 功能入口：`/0-loop-dispatcher`
- Bug 入口：`/bug-triage`

## 前端克隆

前端克隆相关代码、脚本和模板已从本仓库移除，独立仓库为：

- <https://github.com/chentianxiong123/webclone-skill>

## 知识库

MemoryNote 知识库相关内容也已从本仓库移除，独立仓库为：

- <https://github.com/chentianxiong123/MemoryNote>