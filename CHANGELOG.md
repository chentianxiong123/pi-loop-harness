# Changelog

## Unreleased

### Removed

- 前端克隆 `webclone-skill` 全部内容：`SKILL.md`、`references/`、`scripts/`、`templates/`、`agents/openai.yaml`、`setup.sh`、`setup.bat`、`requirements.txt`
- 根级 `web-clone-monorepo` 配置：`pnpm-lock.yaml`、`turbo.json`、`vitest.config.ts`、`vitest.workspace.ts`、`tsconfig.json`、`tsconfig.base.json`、`eslint.config.js`、`prettier.config.js`
- MemoryNote 知识库配置与文档：`.env.example`、`docker-compose.dev.yaml`、`docs/PROJECT_HANDOVER.md`、`docs/PROJECT_TAKEOVER.md`、`docs/architecture-closed-loop.md`、`docs/v1/*`、`docs/plan-visualize-and-kb.md`

### Changed

- 根 `package.json` 改为 `pi-loop-harness` workspace，仅保留框架与可选 `apps/pi-web` 脚本
- `pnpm-workspace.yaml` 只保留 `apps/*`
- `docs/plan-platform-visualization.md` 只保留 Loop 平台可视化与 inbox/runner 部分
- 前端克隆独立仓库：<https://github.com/chentianxiong123/webclone-skill>
- MemoryNote 独立仓库：<https://github.com/chentianxiong123/MemoryNote>