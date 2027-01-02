# 后端开发指南

技术栈：Go ≥ 1.25 + GoFrame v2（`github.com/gogf/gf/v2` v2.10.7）。

## 目录约定

| 目录 | 说明 | 是否手写 |
|---|---|---|
| `api/<module>/v1/` | 入出参结构 + `g.Meta` 路由注解 + `v:` 校验 | 手写 |
| `internal/controller/<module>/` | 控制器，只转发 service | `gf gen ctrl` 生成骨架 + 手写方法 |
| `internal/logic/<module>/` | 业务实现 | 手写 |
| `internal/service/` | 服务接口 | `gf gen service` 生成，不手改 |
| `internal/dao/`、`internal/model/entity/`、`internal/model/do/` | 数据层 | `gf gen dao` 生成，不手改 |
| `internal/config/` | 强类型配置加载与校验、`.env` / `GF_` 环境变量覆盖 | 手写 |
| `internal/pkg/jwt/` | HS256 双 token 与 jti 黑名单（gcache / Redis） | 手写 |
| `internal/middleware/` | 中间件（工厂函数返回 `ghttp.HandlerFunc`） | 手写 |
| `internal/bootstrap/dbinit/` | `db:init` 的 DDL 执行与种子调用 | 手写 |
| `internal/bootstrap/seed/` | 模块化种子数据（Go，幂等） | 手写 |
| `internal/consts/` | 常量、错误码 | 手写 |
| `internal/cmd/` | 命令入口与 `router.go` 路由注册 | 手写 |
| `manifest/sql/{mysql,sqlite}.sql` | 建表 DDL（仅 DDL，两份同步） | 手写 |
| `manifest/sql/embed.go` | 用 `go:embed` 嵌入 DDL 的 `sqlfs` 包 | 手写 |
| `manifest/config/config.yaml` | 配置 | 手写 |

## 代码生成

```bash
cd server
go run main.go db:init   # 先生成本地表（默认 SQLite）
gf gen dao               # 表 -> internal/dao、internal/model/entity、internal/model/do
gf gen service           # internal/logic -> internal/service 接口
gf gen ctrl              # api -> internal/controller 骨架
```

- `hack/config.yaml` 中配置了 `gf` CLI 使用的数据库连接（本地 SQLite，仅开发期使用，不写真实密钥）
- 生成 dao 前先执行 `go run main.go db:init`，确保本地表已创建
- 生成文件由生成器维护，**禁止手改**（`gf gen dao` 的内层 `dao/internal`、`model/entity`、`model/do` 含 `DO NOT EDIT` 头，外层 `dao` 包装文件可能不含该标记）

## 约定

- 配置由 `internal/config.Load(ctx)` 一次性读取并注入，业务代码不直接散落 `g.Cfg().MustGet`；环境变量覆盖由 `ApplyEnvOverrides` 在启动与 `db:init` 时显式应用
- 中间件链固定顺序：`CORS → RequestLog → Response → Auth → Permission`，均为工厂函数返回 `ghttp.HandlerFunc`；`CORS/RequestLog/Response` 在 `internal/cmd/router.go` 用 `s.Use` 全局挂载（覆盖未匹配路由、方法不允许与 panic 的统一响应），`Auth/Permission` 通过 `/api/v1` 分组 `group.Middleware` 挂载
- 错误返回使用 `internal/consts/code.go` 中定义的错误码（`gcode.New`），由 `middleware.Response` 统一包装
- 入参校验用 GoFrame `v:` 标签，校验失败由中间件转为 `40000` + 中文 message
- 业务错误（用户名已存在、不能删除内置角色等）使用 `1xxxx` 段错误码，HTTP 200
- 数据库访问一律走 `dao`/`g.DB()`/`g.Model()`，**不写 MySQL 方言 SQL**
- 所有列表接口统一分页参数 `page`（默认 1）、`pageSize`（默认 20，最大 100），响应 `{list, total, page, pageSize}`
- 新增模块/接口的完整步骤见 [扩展指南](./extension.md)
