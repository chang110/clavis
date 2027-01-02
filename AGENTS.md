# Clavis — AI 协作说明

本文件是 Clavis 项目对 AI 编码助手的唯一权威说明。开始任务前先读完本文件，再按「动手前必读」进入对应文档。

## 项目速览

- 技术栈：后端 GoFrame v2（Go ≥ 1.25，`server/`）；前端 Vue Vben Admin 5.7 + Element Plus（`web/`，pnpm 10.33.4，Node ^22.18.0 || ^24.0.0）
- 端口：后端 `:8000`，前端开发 `:5777`；接口前缀 `/api/v1`
- 响应体：`{code, message, data}`，`code=0` 成功；HTTP 401 未认证（触发前端刷新），HTTP 403 无权限
- 数据表统一前缀 `cl_`；权限码 `模块:资源:动作`；刷新令牌 Cookie 名 `clavis_refresh_token`
- 设计文档：`docs/superpowers/specs/2027-01-01-clavis-design.md`
- 目录地图：`server/` GoFrame 后端 · `web/` Vben 5 前端 monorepo · `docs/` 开发文档 · `scripts/` 校验脚本 · `deploy/` 部署模板 · `.github/` CI 与模板

## 动手前必读（按任务）

| 任务 | 先读 |
|---|---|
| 新增 API / 模块 / 页面 / 权限码 / 配置 / 错误码 | `docs/extension.md`（照清单做） |
| 改表结构 | `docs/database.md` + `server/manifest/sql/{mysql,sqlite}.sql` 两份 + `gf gen dao` |
| 改配置 | `docs/configuration.md` |
| 改前端页面 / 菜单 | `docs/frontend.md` |
| 改部署模板 / 镜像 / Nginx | `docs/deployment.md` |
| 提 PR / 提交规范 | `CONTRIBUTING.md` |

## 硬性约定（不得违反）

1. **原创**：仓库任何文件不得出现其他开源 admin 框架的名称、标识、命名或文案；命名只用本项目体系（`cl_` 前缀、`模块:资源:动作`、`clavis_refresh_token`）
2. **文档同提交**：代码变更必须在同一提交更新对应文档，并更新 `CHANGELOG.md` 的 `Unreleased` 段
3. **Vben 上游文件**：最小改动，保留 `web/LICENSE` 与版权注释；`packages/`、`internal/` 非必要不改
4. **扩展登记**：路由与中间件只在 `server/internal/cmd/router.go` 注册；菜单与权限码只写在 `server/internal/bootstrap/seed/seed_<module>.go`（或通过后台菜单管理）
5. **生成文件不手改**：`internal/dao`、`internal/model/entity`、`internal/model/do`、`internal/service` 与 `gf gen ctrl` 骨架用 `gf gen ...` 重新生成
6. **权限码**：格式 `scope:resource:action`，新增后同步 `docs/permissions.md`（CI 会校验一致性）
7. **SQL**：一律走 GoFrame ORM，不写 MySQL 方言；DDL 两份（mysql/sqlite）同步改且幂等；种子用 Go 写（`internal/bootstrap/seed`）且幂等
8. **文件头注释**：新增/修改关键文件时写文件头「约定」块（职责 / 该改哪里 / 禁止事项 / 相关文档，见设计 §12.3）

## 常用命令

| 目的 | 命令 |
|---|---|
| 初始化数据库（SQLite 默认） | `cd server && go run main.go db:init` |
| 启动后端 | `cd server && go run main.go` |
| 后端测试 | `cd server && go vet ./... && go test ./...` |
| 生成数据层代码 | `cd server && gf gen dao` |
| 生成 service 接口 | `cd server && gf gen service` |
| 生成 controller 骨架 | `cd server && gf gen ctrl` |
| 启动前端 | `cd web && pnpm install && pnpm dev:ele` |
| 前端类型检查 | `cd web && pnpm check:type` |
| 构建前端 | `cd web && pnpm build:ele` |
| 文档与约定检查 | `node scripts/check-docs.mjs` |
| 部署模板检查 | `make deploy-check` |

## 提交前检查清单

- [ ] `cd server && go vet ./... && go test ./...`
- [ ] `cd web && pnpm check:type && pnpm build:ele`
- [ ] `make license-check`
- [ ] `node scripts/check-docs.mjs`
- [ ] `make deploy-check`
- [ ] 对应文档已更新（列出路径）
- [ ] `CHANGELOG.md` 的 `Unreleased` 段已更新
- [ ] 无第三方项目痕迹
