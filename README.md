# pi-loop-harness

An autonomous development harness for agents such as pi and dsh: persistent task progress, verification, recovery, and necessary human notifications. The complete unattended execution loop remains under development.

Upstream scaffolding tools may initialize target projects directly. A custom platform CLI and the reference application templates are optional. See the [platform scope and initialization decisions](docs/2026-12-04-平台定位与初始化边界.md).

## Development direction

The minimal templates live in sibling repositories: **React + TypeScript + Vite / Go + Gin / GORM + SQLite** for web and server projects, and **React + TypeScript + Vite / Go + Wails 3 / GORM + SQLite** for desktop projects. See the [template catalog and creation commands](templates/README.md) and [development images](environments/README.md). The existing `framework/` retains the earlier example and workflow.

See the [development decisions](docs/2026-12-03-pi-loop-harness-开发理念与模板选型.md), [implementation and validation record](docs/2026-12-03-模板搭建与验证.md), and [documentation index](docs/README.md).

```sh
python3 scripts/templates.py list
python3 scripts/templates.py create gin /path/to/new-project
python3 scripts/templates.py run /path/to/new-project install
```

## What is inside

- `templates/`, `scripts/templates.py` — pinned template catalog and project creation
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
