# pi-loop-harness

面向 pi、dsh 等 agent 的自主开发平台：持久化任务进展、验证结果、处理失败并发送必要通知。完整无人值守执行闭环仍在开发。

目标项目可以直接由 agent 调用上游工具初始化，自建 CLI 与参考模板均为可选。最新边界见[平台定位与初始化决策](docs/2026-12-04-平台定位与初始化边界.md)。

## 开发方向

两套最小模板源码已放在同级独立仓库：Web／服务端采用 **React + TypeScript + Vite / Go + Gin / GORM + SQLite**，桌面客户端采用 **React + TypeScript + Vite / Go + Wails 3 / GORM + SQLite**。使用入口见[模板清单](templates/README.md)，开发镜像见[环境说明](environments/README.md)。原 `framework/` 保留旧示例和现有流程。

项目理念与实施顺序见[开发决策](docs/2026-12-03-pi-loop-harness-开发理念与模板选型.md)，实际落地与验证见[模板搭建记录](docs/2026-12-03-模板搭建与验证.md)，全部文档见[文档索引](docs/README.md)。

```sh
python3 scripts/templates.py list
python3 scripts/templates.py create gin /path/to/new-project
python3 scripts/templates.py run /path/to/new-project install
```

## 仓库内容

- `templates/`、`scripts/templates.py` — 独立模板清单、固定版本与项目创建入口
- `environments/` — Go / Node 公共开发镜像及 Wails 派生镜像
- `framework/` — 保留的旧 React / Go / SQLite 示例
- `framework/.pi/` — Loop skills、agents、run-state 账本、权限门、subagent 工具
- `docs/` — 架构、流程，以及 pi-web 删除后保留的设计参考
- `docs/pi-web-reference.md` — 删除 `apps/pi-web` 前保留的 Loop 可视化/runner 设计

## 旧示例运行方式

```bash
make -C framework frontend-install
make -C framework frontend-typecheck
make -C framework test
make -C framework build
make -C framework run
```

前端独立开发（另开终端）：

```bash
pnpm --dir framework/frontend dev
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
