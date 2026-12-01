# Changelog

## Unreleased

### Removed

- 前端克隆 `webclone-skill` 全部内容：`SKILL.md`、`references/`、`scripts/`、`templates/`、`agents/openai.yaml`、`setup.sh`、`setup.bat`、`requirements.txt`
- 根级 `web-clone-monorepo` 配置：`pnpm-lock.yaml`、`turbo.json`、`vitest.config.ts`、`vitest.workspace.ts`、`tsconfig.json`、`tsconfig.base.json`、`eslint.config.js`、`prettier.config.js`

### Changed

- 根 `package.json` 改为 `pi-loop-harness` workspace，仅保留框架与可选 `apps/pi-web` 脚本
- `pnpm-workspace.yaml` 只保留 `apps/*`
- 前端克隆独立仓库：<https://github.com/chentianxiong123/webclone-skill>