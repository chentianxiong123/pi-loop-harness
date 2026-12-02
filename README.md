# pi-loop-harness

Pi Loop second-development base: `.pi` development workflow plus a Go application framework template.

## What is inside

- `framework/` — Go / htmx / SQLite application template
- `framework/.pi/` — Loop skills, agents, run-state ledger, permission gate, subagent tooling
- `docs/` — architecture, workflow, and ported pi-web design references
- `docs/pi-web-reference.md` — Pi Web Loop visualization/runner patterns kept after removing `apps/pi-web`

## Quick start

```bash
make -C framework build
make -C framework test
make -C framework run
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