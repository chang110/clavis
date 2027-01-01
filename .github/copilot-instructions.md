# Copilot instructions — Clavis

完整约定见 `AGENTS.md`（唯一权威）与 `docs/extension.md`（扩展流程）。

必须遵守：
- 文档与代码同提交，更新 `CHANGELOG.md` 的 `Unreleased` 段
- 路由与中间件只在 `server/internal/cmd/router.go` 注册；菜单/权限码只写在 `server/internal/bootstrap/seed/seed_<module>.go`（或通过后台菜单管理）
- 生成文件（`internal/dao`、`internal/model/entity`、`internal/model/do`、`internal/service`、`gf gen ctrl` 骨架）不手改
- 权限码格式 `scope:resource:action`，新增后同步 `docs/permissions.md`
- 命名只用 `cl_` 前缀 / `模块:资源:动作` / `clavis_refresh_token`；不引入其他开源 admin 框架的名称、文案或代码
- 新增/修改关键文件时写文件头「约定」注释块
