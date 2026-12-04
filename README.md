# pi-loop-harness

An autonomous development harness for agents such as pi and dsh: persistent task progress, verification, recovery, and necessary human notifications. The complete unattended execution loop remains under development.

Agents initialize target projects using upstream tools. This platform does not currently distribute its own application templates or require a custom CLI. See the [platform scope and initialization decisions](docs/2026-12-04-平台定位与初始化边界.md).

## Development direction

Preferred stacks are **React + TypeScript + Vite / Go + Gin / GORM + SQLite** for web and server projects, and **React + TypeScript + Vite / Go + Wails 3 / GORM + SQLite** for desktop projects. Agents use [upstream initialization](templates/README.md) and the [development environments](environments/README.md). The existing `framework/` retains the earlier example and workflow.

See the [development decisions](docs/2026-12-03-pi-loop-harness-开发理念与模板选型.md), [implementation and validation record](docs/2026-12-03-模板搭建与验证.md), and [documentation index](docs/README.md).

## What is inside

- `skills/project-init/` — classify project intent and choose an initialization path
- skills/gin-project-init/ — detailed Gin initialization manual
- skills/wails3-project-init/ — detailed Wails 3 initialization manual
- `templates/README.md` — upstream initialization guidance; no application source templates
- `environments/` — shared Go / Node development image and Wails derivative
- `framework/` — retained earlier React / Go / SQLite example
- `framework/.pi/` — Loop skills, agents, run-state ledger, permission gate, subagent tooling
- `docs/` — architecture, workflow, and ported pi-web design references
- `docs/pi-web-reference.md` — Pi Web Loop visualization/runner patterns kept after removing `apps/pi-web`

## Run the earlier example

```bash
make -C framework frontend-install
make -C framework frontend-typecheck
make -C framework test
make -C framework build
make -C framework run
```

For frontend hot reload, run Vite in another terminal:

```bash
pnpm --dir framework/frontend dev
```

The development flow is driven by the `.pi` skills:

- feature entry: `/0-loop-dispatcher`
- bug entry: `/bug-triage`

## Frontend cloning

The website cloning tooling has been removed from this repository and lives independently at:

- https://github.com/chentianxiong123/webclone-skill

## Knowledge base

The MemoryNote knowledge base tooling has also been removed from this repository and lives independently at:

- https://github.com/chentianxiong123/MemoryNote
