# 贡献指南

感谢你参与 Clavis。提交前请阅读本指南与 [AGENTS.md](./AGENTS.md)。

## 开发环境

- Go ≥ 1.25（`GOTOOLCHAIN=auto` 可自动拉取工具链）
- Node ^22.18.0 或 ^24.0.0，pnpm 10.33.4（`corepack enable` 或 `npx -y pnpm@10.33.4`）
- MySQL 8（可选，默认用 SQLite）
- Docker Engine + Docker Compose v2（可选，仅部署模板/部署走查需要）

## 开始开发

1. 读 [AGENTS.md](./AGENTS.md) 与 [docs/extension.md](./docs/extension.md)
2. Fork 并新建分支：`feat/<scope>/<summary>`、`fix/<scope>/<summary>`、`docs/<summary>`
3. 按 `docs/extension.md` 的流程改代码；同步更新文档与 `CHANGELOG.md` 的 `Unreleased` 段
4. 本地检查：

```bash
(cd server && go vet ./... && go test ./...)
(cd web && pnpm check:type && pnpm build:ele)
make license-check
node scripts/check-docs.mjs
make deploy-check
```

## 部署模板改动

- 修改 `deploy/`、`.dockerignore`、部署相关脚本或 Nginx 配置时，运行 `make deploy-check`，并同步更新 `docs/deployment.md`
- 只提交 `deploy/.env.example` 与公开占位值；不要提交 `deploy/.env` 或任何真实密钥
- 修改镜像、服务、端口、环境变量或反代路径时，同时更新 `scripts/check-deploy.mjs` 与部署指南

## 提交规范（Conventional Commits）

格式：`<type>(<scope>): <说明>`

- type：`feat`、`fix`、`docs`、`refactor`、`test`、`chore`、`ci`
- scope：`server`、`web`、`docs`、`ci`、`deploy`（可省略）
- 示例：`feat(server): add batch disable users api`、`docs: update extension guide`

## PR 要求

- 填写 [PR 模板](./.github/PULL_REQUEST_TEMPLATE.md) 的检查清单
- 功能/接口/配置/表结构变更必须同 PR 更新文档
- 不包含其他开源 admin 框架的名称、文案或复制代码
- 新增/修改关键文件时写文件头「约定」注释（见设计文档 §12.3）
- 部署模板改动已通过 `make deploy-check` 并同步 `docs/deployment.md`

## 代码风格

- Go：`gofmt`、`go vet`；接口定义放 `server/api/<module>/v1`，业务放 `internal/logic`
- 前端：遵循仓库 lint 配置；页面放 `web/apps/web-ele/src/views/<module>/<page>/index.vue`
- 注释与文档以中文为主

## 许可证

提交贡献即表示你同意以 [MIT](./LICENSE) 许可证发布你的贡献。
