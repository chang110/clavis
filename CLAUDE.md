# CLAUDE.md

本项目的 AI 协作约定见 [AGENTS.md](./AGENTS.md)（唯一权威）。
扩展流程见 [docs/extension.md](./docs/extension.md)，设计与规范见 [docs/superpowers/specs/2027-01-01-clavis-design.md](./docs/superpowers/specs/2027-01-01-clavis-design.md)。

要点速记：文档随代码同提交；路由只在 `server/internal/cmd/router.go` 登记；菜单/权限码只走 `server/internal/bootstrap/seed/seed_<module>.go` 或后台菜单管理；生成文件不手改；命名遵守 `cl_` / `模块:资源:动作`；仓库内不出现其他 admin 框架痕迹。
