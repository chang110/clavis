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

### Fixed

- 统一响应中间件修复框架错误、panic 与未匹配路由路径：错误优先于已写缓冲，框架错误归一化为 40000/40400/50000，5xx 对外仅返回通用文案并记录完整错误；CORS/RequestLog/Response 改为全局中间件以覆盖未匹配路由与方法不匹配；移除对 Redis 适配器的隐式依赖并补充黑名单 Redis 客户端测试
- 处理 PR 评审：CORS 默认改为显式本地来源，仅显式来源发送 credentials（`*` 不再允许 credentials）；错误响应 `data` 恒为 `null`；已写缓冲的非 200 响应同样归一化并脱敏；Auth 免登录白名单按 HTTP 方法 + 路由模板匹配；Redis 黑名单 TTL 向上取整且至少 1 秒；同步架构/配置/部署/后端文档与设计示例并补充对应测试
- 处理第二轮 PR 评审：`jwt.secret` 改为必填且至少 32 字节，拒绝空值、公开占位值与过短密钥（`config.yaml` 默认留空，同步配置/开发/部署文档与设计说明）；计划中的 Response/Auth/CORS 示例与最终实现对齐，避免重新引入错误数据泄露、公开路由绕过与不安全 CORS 默认值
