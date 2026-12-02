# Changelog

## Unreleased

### Removed

- 前端克隆 `webclone-skill` 全部内容：`SKILL.md`、`references/`、`scripts/`、`templates/`、`agents/openai.yaml`、`setup.sh`、`setup.bat`、`requirements.txt`
- 根级 `web-clone-monorepo` 配置：`pnpm-lock.yaml`、`turbo.json`、`vitest.config.ts`、`vitest.workspace.ts`、`tsconfig.json`、`tsconfig.base.json`、`eslint.config.js`、`prettier.config.js`
- MemoryNote 知识库配置与文档：`.env.example`、`docker-compose.dev.yaml`、`docs/PROJECT_HANDOVER.md`、`docs/PROJECT_TAKEOVER.md`、`docs/architecture-closed-loop.md`、`docs/v1/*`、`docs/plan-visualize-and-kb.md`
- `apps/pi-web` 整套 Next.js Web 控制台
- 根级 `pnpm-workspace.yaml` 与 `web:*` 脚本
- `old/` 历史归档目录；历史内容保留在远端 `archive/confrontation-loop-workflow` 与 `archive/project-archive-skills` 分支

### Changed

- 新增 `docs/pi-web-reference.md`，保留 `.pi` 只读 API、角色/stage 映射、TaskSidebar、runner/inbox 闭环设计
- 根 `package.json` 只保留 `framework:*` 脚本
- `docs/plan-platform-visualization.md` 只保留 Loop 平台可视化与 inbox/runner 部分
- 前端克隆独立仓库：<https://github.com/chentianxiong123/webclone-skill>
- MemoryNote 独立仓库：<https://github.com/chentianxiong123/MemoryNote>