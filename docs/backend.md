# 后端开发指南

技术栈：Go ≥ 1.25 + GoFrame v2（`github.com/gogf/gf/v2` v2.10.7）。

## 目录约定

| 目录 | 说明 | 是否手写 |
|---|---|---|
| `api/<module>/v1/` | 入出参结构 + `g.Meta` 路由注解 + `v:` 校验 | 手写 |
| `internal/controller/<module>/` | 控制器，只转发 service | `gf gen ctrl` 生成骨架 + 手写方法 |
| `internal/logic/<module>/` | 业务实现 | 手写 |
| `internal/service/` | 服务接口（每个 logic 模块一个文件） | `gf gen service` 生成，不手改 |
| `internal/logic/logic.go` | 空白导入所有 logic 包以触发 `init` 注册 | `gf gen service` 生成/维护，不手改 |
| `internal/model/`（非生成子目录） | 响应包装、上下文用户、各模块 DTO（如 `dict.go`、`stats.go`） | 手写 |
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
- 生成文件由生成器维护，**禁止手改**（`gf gen dao` 的内层 `dao/internal`、`model/entity`、`model/do` 含 `DO NOT EDIT` 头，外层 `dao` 包装文件可能不含该标记；同样不要手改 `api/<module>/<module>.go`、`internal/service/*.go`、`internal/logic/logic.go`，需要变更时重新生成）
- `gf gen service` 只扫描 `internal/logic` 的**直接子目录**（模块目录扁平，如 `internal/logic/example`，不要再嵌套 `internal/logic/system/user`）；logic 接收者命名为 `s<Module>`（如 `sArticle`）时生成 `IArticle` 接口、`Article()` 访问器与 `RegisterArticle()` 注册函数；logic 文件通过 `init(){ service.RegisterArticle(New()) }` 注册，`internal/logic/logic.go` 空白导入所有 logic 包，`internal/cmd/router.go` 空白导入 `internal/logic` 确保任何二进制（含测试）都触发服务注册
- `gf gen ctrl` / `gf gen ctrl -m -y` 生成 `api/<module>/<module>.go` 接口与 `internal/controller/<module>` 骨架（如 `example.go`、`example_new.go`、`example_v1_article.go`），controller 方法只转发 `service.X()`；手写的 `api/<module>/v1/*.go`、controller 实现、`internal/logic/*/*.go` 需在前 40 行写「约定」文件头
- `g.Meta` 的 `path` 必须写完整相对路径（相对 `/api/v1` 分组，如 `/example/articles`、`/example/articles/{id}`，不写 `/api/v1` 前缀），`group.Bind` 不会按包名或控制器名推导路径前缀
- 新增模块完整步骤见 [扩展指南](./extension.md)

## 约定

- 配置由 `internal/config.Load(ctx)` 一次性读取并注入，业务代码不直接散落 `g.Cfg().MustGet`；环境变量覆盖由 `ApplyEnvOverrides` 在启动与 `db:init` 时显式应用
- 中间件链固定顺序：`CORS → RequestLog → Response → Auth → Permission`，均为工厂函数返回 `ghttp.HandlerFunc`；`CORS/RequestLog/Response` 在 `internal/cmd/router.go` 用 `s.Use` 全局挂载（覆盖未匹配路由、方法不允许与 panic 的统一响应），`Auth/Permission` 通过 `/api/v1` 分组 `group.Middleware` 挂载
- 错误返回使用 `internal/consts/code.go` 中定义的错误码（`gcode.New`），由 `middleware.Response` 统一包装：`CodeBusiness`=10000（业务错误，HTTP 200，如用户名已存在、不能删除内置角色、菜单有子节点）、`CodeInvalidParam`=40000（参数/业务参数校验失败，HTTP 400）、`CodeUnauthorized`=40100（HTTP 401）、`CodeForbidden`=40300（HTTP 403）、`CodeNotFound`=40400（HTTP 404，不存在或已软删除）、`CodeInternalError`=50000（HTTP 500，对外通用文案并记录完整错误）
- 入参校验用 GoFrame `v:` 标签，校验失败由中间件转为 `40000` + 中文 message；逻辑层业务规则校验失败使用 `consts.CodeInvalidParam`/中文消息，资源不存在使用 `consts.CodeNotFound`，重复/冲突等业务错误使用 `consts.CodeBusiness`
- 认证：公开接口白名单 `publicRoutes` 在 `internal/middleware/auth.go`（`POST /api/v1/auth/login`、`POST /api/v1/auth/refresh`、`POST /api/v1/auth/logout`，按 method + 完整路由模板匹配；登出可不带有效 access token，凭 refresh Cookie 撤销并清 Cookie）；登录即可白名单 `loginOnlyRoutes` 在 `internal/middleware/permission.go`（七条，见 [架构说明](./architecture.md)）；其余接口由 `Permission` 检查 `cl_api` 与 `cl_role_api` 绑定，`super_admin` 直接放行，未登记 `cl_api` 的受保护接口默认拒绝（fail-closed，返回 40300），仅 `loginOnlyRoutes` 白名单与 `super_admin` 例外，无权限返回 40300；Auth 校验令牌后实时查询 `cl_user`（未软删且 `status=1`）与启用角色，access token 中的 `roles` claims 不作为授权依据，禁用/软删用户立即 401、角色绑定或状态变更立即生效
- 认证响应例外：`POST /api/v1/auth/refresh` 成功返回纯字符串新 access token（不是 JSON 包装），同时轮换 refresh Cookie；旧 refresh 经 `ConsumeRefreshToken` 原子消费（gcache 加锁 / Redis `SET NX EX`），并发重放仅一个成功；`logout` 为公开接口，可解析的 access/refresh 吊销写失败时返回错误并保留 Cookie，无有效 access token 时仍凭 refresh Cookie 撤销并清 Cookie；其余接口统一 `{code, message, data}`
- 密码校验：创建用户与重置密码要求 6–64 个字符且 UTF-8 编码不超过 72 字节（bcrypt 上限，超限返回 `40000` 中文提示）
- 更新语义：保持原值的状态字段用 `*int`（nil 表示保持）；必填状态字段用 `*int` + `v:"required#请选择状态"` 并在 logic 补 nil 校验，禁止用 `int` 零值代表缺省导致静默覆盖
- 用户名校验在 trim 后按 rune 长度 3–32 位判断；内置角色（`super_admin`、`admin`、`user`）不可删除、不可修改 `code`，`super_admin` 不可禁用；内置管理员账号 `admin` 不可删除、不可禁用，且必须保留 `super_admin` 角色绑定
- 软删除：`cl_user`、`cl_example_article` 含 `deleted_at`，GoFrame ORM 默认查询自动过滤；唯一性检查（用户名、示例种子标题等）使用 `Unscoped()` 包含软删除行；删除为写入 `deleted_at` 并在同一事务清理关联（如 `cl_user_role`、`cl_role_menu`/`cl_role_api`）
- 事务：跨表写操作使用 `g.DB().Transaction(ctx, func(ctx, tx) error { ... })`；种子写入同样在事务内并幂等；数据库访问一律走 `dao`/`g.DB()`/`g.Model()`，**不写 MySQL 方言 SQL**
- 所有列表接口统一分页参数 `page`（默认 1）、`pageSize`（默认 20，最大 100），响应 `{list, total, page, pageSize}`
- 新增模块/接口的完整步骤见 [扩展指南](./extension.md)
