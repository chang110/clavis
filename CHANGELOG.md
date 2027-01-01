# Changelog

本项目遵循 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.1.0/) 与 [语义化版本](https://semver.org/lang/zh-CN/)。

## [Unreleased]

### Added

- 仓库骨架：`.gitignore`、`.editorconfig`、`LICENSE`
- 第三方许可证与版权声明 `THIRD_PARTY_NOTICES.md`
- AI 协作入口：`AGENTS.md`、`CLAUDE.md`、`.github/copilot-instructions.md`
- 根文档：`README.md`、`README.en.md`、`CONTRIBUTING.md`
- 开发文档骨架：`docs/*.md`（architecture、extension、backend、frontend、configuration、database、permissions、development、deployment、roadmap）
- 文档与约定校验脚本 `scripts/check-docs.mjs`
- PR / Issue 模板、根 `Makefile`
- CI：`license-check`、`docs-check`
- 后端底座：GoFrame 工程与强类型配置（含 `.env` / `GF_` 环境变量覆盖）、统一响应 `{code,message,data}` 与错误码/HTTP 状态映射、JWT 双 token 与 jti 黑名单（gcache/Redis 可选）、CORS/RequestLog/Response/Auth/Permission 中间件
- `db:init` 数据库初始化（MySQL/SQLite 幂等 DDL + Go 种子框架）、10 张表与 `gf gen dao` 生成的数据层
- CI 增加 `server` job（`go vet` / `go test` / `go build`）
