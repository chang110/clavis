# 架构说明

## 总览

```mermaid
flowchart LR
  B[浏览器 / web-ele] -->|"HTTP /api/v1"| S[GoFrame server]
  S --> MW1[CORS] --> MW2[RequestLog] --> MW3[Response] --> MW4[Auth] --> MW5[Permission]
  MW5 --> C[Controller] --> L[Logic] --> D[DAO] --> DB[(MySQL / SQLite)]
```

## 后端分层

| 层 | 目录 | 职责 |
|---|---|---|
| 接口定义 | `server/api/<module>/v1` | 入出参结构 + `g.Meta`（path/method/校验 `v:`） |
| 控制器 | `server/internal/controller/<module>` | 只做转发，不写业务 |
| 业务逻辑 | `server/internal/logic/<module>` | 业务实现；`gf gen service` 生成接口到 `internal/service` |
| 数据访问 | `server/internal/dao`、`internal/model/entity`、`internal/model/do` | `gf gen dao` 生成，不手改 |
| 配置 | `server/internal/config` | 强类型加载与校验；`.env` 与 `GF_` 环境变量覆盖（`ApplyEnvOverrides`） |
| 令牌 | `server/internal/pkg/jwt` | HS256 双 token 与 jti 黑名单（gcache / Redis 可选） |
| 中间件 | `server/internal/middleware` | CORS / RequestLog / Response / Auth / Permission（工厂函数返回 `ghttp.HandlerFunc`） |
| 初始化 | `server/internal/bootstrap/dbinit`、`server/manifest/sql/embed.go` | 按驱动执行嵌入 DDL，再调用 `seed.Run` |
| 种子 | `server/internal/bootstrap/seed` | 模块化 Go 种子，`db:init` 执行，幂等 |

## 启动与初始化流程

- 启动：`main.go` 注册 mysql/sqlite 驱动 → `cmd.Main` → `config.Load` → `jwt.NewBlacklist` / `jwt.New` → `g.Server()` → `registerRoutes` → `s.Run()`。
- `db:init`：由 `database.default.link` 前缀确定 mysql/sqlite → 执行嵌入的 DDL 全部语句 → `seed.Run` 按 `seed.All` 顺序执行（幂等）。

## 中间件链（顺序）

CORS → RequestLog → Response 通过 `s.Use` 全局挂载，覆盖所有请求（包括未匹配路由、方法不允许与 panic）；Auth → Permission 只挂在 `/api/v1` 路由分组上，仅参与已匹配路由。

1. `middleware.CORS(allowOrigins)`：跨域（配置项 `cors.allowOrigins`，逗号分隔；显式列出的来源回显 Origin、设置 `Vary: Origin` 并允许 credentials；`*` 仅设置 `Access-Control-Allow-Origin: *` 且不发送 credentials；OPTIONS 预检直接返回 204）
2. `middleware.RequestLog()`：透传/生成 `X-Request-Id`，记录 method/path/最终状态码/耗时；位于 `Response` 外层以记录最终状态码
3. `middleware.Response()`：统一响应 `{code, message, data}` 与错误码 → HTTP 状态映射；错误响应 `data` 恒为 `null`；错误与框架层/handler 写入的非 200 状态优先于已写缓冲（panic recover 文本与自写 5xx 文本会被丢弃并脱敏）；框架错误统一归一化（ValidationFailed/InvalidParameter→40000、CodeNotFound→40400、CodeInternalError/数据库/未知框架码→50000；Clavis 4xxxx 与业务 1xxxx 保留）；5xx 对外仅返回通用文案，完整错误写日志；未匹配路由（含方法不允许）的框架 404 经 `normalizeStatus` 输出统一 JSON；仅当 handler 已自行写出 200 响应（如 `/api/v1/auth/refresh` 纯字符串、`/api.json`、`/swagger`）时跳过包装
4. `middleware.Auth(tokens)`：解析 `Authorization: Bearer`，校验签名/过期/类型/黑名单，设置当前用户到 ctx；免登录白名单 `POST /api/v1/auth/login`、`POST /api/v1/auth/refresh`（按 HTTP 方法 + 完整路由模板匹配）
5. `middleware.Permission()`：按 `(method, 路由模板)` 查 `cl_api` 与角色绑定；`super_admin` 直接放行；未登记接口只要求登录；失败返回 40300

路由模板通过 `currentRoute(r)` 从 `r.GetServeHandler().Handler.Router.Uri` 获取（如 `/api/v1/system/users/{id}`，未命中路由时为空），与 `cl_api.path` 存储形式一致。未匹配路由不会执行 Auth/Permission，直接由全局 CORS/RequestLog/Response 返回统一 404 JSON。

## 鉴权与令牌

1. `POST /api/v1/auth/login` → 返回 `{accessToken}` 并下发 HttpOnly Cookie `clavis_refresh_token`
2. 后续请求携带 `Authorization: Bearer <accessToken>`
3. access token 过期/无效 → HTTP 401 → 前端自动 `POST /api/v1/auth/refresh` 换取新 token 并重放请求；失败则登出
4. 权限判定：角色 → `cl_role_api` → `cl_api`；`super_admin` 角色直接放行
5. 按钮级权限码：`/auth/codes` 返回当前用户所有可用菜单节点的 `permission`（去重排序；`super_admin` 取全部启用菜单，其余按启用角色绑定）

JWT 使用 HS256：access payload 含 `uid, username, roles[], typ=access, iss=clavis, sub=uid, jti, iat, exp`（默认 30 分钟）；refresh 同理 `typ=refresh`（默认 7 天）。黑名单 jti 默认存 gcache，`redis.address` 非空时改用 Redis；Auth 中间件检查黑名单；未认证统一 40100 / HTTP 401。

- 登录校验用户名 + bcrypt 密码并拒绝禁用用户；refresh Cookie 名为 `clavis_refresh_token`（Path=/api/v1/auth、HttpOnly、SameSite=Lax、`Secure` 由配置控制）。
- `POST /api/v1/auth/refresh` 读取 Cookie，校验并吊销旧 refresh，重新签发 access + refresh 并轮换 Cookie，返回纯字符串新 access token；旧 refresh 重放返回 40100。
- `POST /api/v1/auth/logout` 吊销当前 refresh 与 Authorization access、清除 Cookie；`GET /api/v1/user/info` 返回用户信息（`homePath=/dashboard/index`）；`GET /api/v1/menu/all` 返回按角色过滤的 Vben 路由树（仅 catalog/menu 节点，按 order 排序）。

## 错误码

| 错误码 | HTTP | 含义 |
|---|---|---|
| `0` | 200 | 成功 |
| `40000`+ | 400 | 参数校验失败/请求非法 |
| `40100` | 401 | 未认证（token 缺失/过期/无效） |
| `40300` | 403 | 已认证但无权限 |
| `40400` | 404 | 资源不存在 |
| `50000` | 500 | 服务内部错误 |
| `1xxxx` | 200 | 业务错误（如用户名已存在） |

错误码到 HTTP 状态由 `internal/consts.HTTPStatus` 映射：0→200、40000+→400、40100→401、40300→403、40400→404、50000→500、1xxxx→200。

框架错误不会原样透传：`CodeValidationFailed`/`CodeInvalidParameter` 归一化为 40000，`CodeNotFound` 为 40400，`CodeInternalError`/数据库错误/未知框架码为 50000；5xx 对外只返回通用中文消息，完整错误与堆栈写入服务端日志。

## 相关文档

[扩展指南](./extension.md) · [后端开发](./backend.md) · [前端开发](./frontend.md) · [配置](./configuration.md) · [权限](./permissions.md)
