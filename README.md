# pi-loop-harness

Pi Loop second-development base: `.pi` development workflow plus a Go application framework template.

## What is inside

- `framework/` — Go / htmx / SQLite application template
- `framework/.pi/` — Loop skills, agents, run-state ledger, permission gate, subagent tooling
- `apps/pi-web` — optional Web UI for Pi sessions and Loop state
- `docs/` — architecture and workflow notes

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