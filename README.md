# pi-loop-harness

Pi Loop second-development base: `.pi` development workflow plus a React + TypeScript + Vite / Go / SQLite application template.

## What is inside

- `framework/` — React + TypeScript + Vite / Go / SQLite application template
- `framework/.pi/` — Loop skills, agents, run-state ledger, permission gate, subagent tooling
- `docs/` — architecture, workflow, and ported pi-web design references
- `docs/pi-web-reference.md` — Pi Web Loop visualization/runner patterns kept after removing `apps/pi-web`

## Quick start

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