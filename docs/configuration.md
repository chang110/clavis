# 配置说明

配置文件：`server/manifest/config/config.yaml`。配置由 `internal/config.Load(ctx)` 一次性读取并校验后注入，业务代码不直接散落 `g.Cfg().MustGet`。

## 配置项

| 配置项 | 默认值 | 说明 |
|---|---|---|
| `server.address` | `:8000` | HTTP 监听地址 |
| `server.openapiPath` | `/api.json` | OpenAPI JSON 路径 |
| `server.swaggerPath` | `/swagger` | Swagger UI 路径 |
| `logger.level` | `all` | 日志级别 |
| `logger.stdout` | `true` | 是否输出到标准输出 |
| `database.default.link` | `sqlite::@file(./clavis.db)` | 数据库连接串；MySQL 示例 `mysql:user:pass@tcp(127.0.0.1:3306)/clavis?loc=Local&parseTime=true` |
| `database.default.debug` | `true` | 是否打印 SQL 调试日志（生产建议 `false`） |
| `jwt.secret` | 空（必填） | JWT 签名密钥；至少 32 字节随机值，拒绝空值、`change-me-in-production` 等公开占位值与过短密钥（可用 `openssl rand -hex 32` 生成） |
| `jwt.accessExpire` | `30m` | access token 有效期（Go duration 字符串，如 `30m`、`168h`） |
| `jwt.refreshExpire` | `168h` | refresh token 有效期（默认 7 天，Go duration 字符串） |
| `jwt.cookieName` | `clavis_refresh_token` | refresh token 的 Cookie 名 |
| `jwt.cookieSecure` | `false` | 生产 HTTPS 环境应设为 `true` |
| `redis.address` | 空 | 配置后 JWT 黑名单改用 Redis，否则用本地 gcache |
| `cors.allowOrigins` | `http://localhost:5777,http://127.0.0.1:5777` | 允许的跨域来源，逗号分隔；显式列出的来源回显 Origin 并允许 credentials（refresh token Cookie）；`*` 仅允许无 credentials 的跨域请求 |
| `app.syncApiOnStart` | `true` | 启动时自动同步已注册路由到 `cl_api`（幂等，只增不删）并补齐内置角色默认 API 绑定；同步失败会阻止启动 |

> 启动 HTTP 服务前必须设置 `jwt.secret`（`config.yaml` 或 `GF_JWT_SECRET`），否则 `config.Load` 报错退出；`db:init` 不校验该密钥。

## 运行时配置行为

- `app.syncApiOnStart: true`（默认）：启动时由 `apiSyncPlugin` 在 GoFrame preBind 路由绑定完成后、开始监听前调用接口同步，扫描 `/api/v1` 分组已注册路由，只补充缺失的 `cl_api` 记录（不删除手工维护的记录），随后 `seed.EnsureDefaultRoleAPIBindings` 幂等补齐默认角色 API 绑定：`admin` 绑定全部 `cl_api`，`user` 绑定 8 条登录/只读接口（详见 [权限模型](./permissions.md)）；未发现业务路由或同步失败返回错误并阻止服务启动。设为 `false` 时跳过启动同步，仍可手动调用 `POST /api/v1/system/apis/sync`。未登记 `cl_api` 的受保护接口默认拒绝（40300，fail-closed），关闭启动同步后需先手动同步并绑定角色再开放接口，否则普通角色访问会返回 403。
- `db:init` 不依赖 `jwt.secret`、`redis.address` 等运行时配置；种子写入内置角色、菜单/按钮权限码、字典、默认管理员 `admin / 123456` 与三篇示例文章，可重复执行。
- 修改配置项后同步更新本文件与 `server/.env.example`；`.env.example` 只列常用示例，未列出的配置项同样按 `GF_` 规则覆盖。

## 环境变量与 `.env`

`server/.env.example` 是环境变量模板：复制为 `server/.env`（已被 `.gitignore` 忽略，禁止提交真实密钥），在 `server/` 目录执行 `go run main.go` 或 `go run main.go db:init` 时生效。

GoFrame 默认只在配置项缺省时回退环境变量，因此 Clavis 在 `internal/config.Load` 与 `dbinit.Run` 开头调用 `ApplyEnvOverrides`：读取当前目录 `.env`（不覆盖已存在的进程环境变量），并把 `GF_<配置路径>` 显式写入内存配置，优先级高于 `config.yaml`。命名规则为 `GF_` + 配置路径转大写、点号换成下划线（如 `database.default.link` → `GF_DATABASE_DEFAULT_LINK`）；只覆盖 `config.yaml` 已声明的叶子配置项。其余配置项同样按此 `GF_` 规则覆盖，不另造前缀。

| 环境变量 | 对应配置 | 示例 |
|---|---|---|
| `GF_SERVER_ADDRESS` | `server.address` | `:8000` |
| `GF_DATABASE_DEFAULT_LINK` | `database.default.link` | `sqlite::@file(./clavis.db)` |
| `GF_DATABASE_DEFAULT_DEBUG` | `database.default.debug` | `false` |
| `GF_JWT_SECRET` | `jwt.secret` | 随机长串 |
| `GF_JWT_ACCESSEXPIRE` | `jwt.accessExpire` | `30m` |
| `GF_JWT_REFRESHEXPIRE` | `jwt.refreshExpire` | `168h` |
| `GF_JWT_COOKIENAME` | `jwt.cookieName` | `clavis_refresh_token` |
| `GF_JWT_COOKIESECURE` | `jwt.cookieSecure` | `true`（生产 HTTPS） |
| `GF_APP_SYNCAPIONSTART` | `app.syncApiOnStart` | `true` |
| `GF_REDIS_ADDRESS` | `redis.address` | `127.0.0.1:6379` |
| `GF_CORS_ALLOWORIGINS` | `cors.allowOrigins` | `https://app.example` |

常用环境变量示例见 `server/.env.example`；部署栈的 Compose 变量模板见 `deploy/.env.example`；未列出的配置项同样可按上述 `GF_` 规则覆盖。

## 部署环境变量（Docker Compose）

`deploy/.env.example` 是 Compose 栈变量模板（`MYSQL_ROOT_PASSWORD`、`MYSQL_DATABASE`、`MYSQL_USER`、`MYSQL_PASSWORD`、`GF_JWT_SECRET`、`HTTP_PORT`、`GF_JWT_COOKIESECURE`、`GF_CORS_ALLOWORIGINS`、`GF_REDIS_ADDRESS`、`TZ`），完整说明与首次启动步骤见 [部署指南](./deployment.md)。

Compose 把 `MYSQL_USER`、`MYSQL_PASSWORD`、`MYSQL_DATABASE` 直接拼入 `GF_DATABASE_DEFAULT_LINK`（`mysql:<user>:<password>@tcp(mysql:3306)/<db>?loc=Local&parseTime=true&charset=utf8mb4`）。数据库密码在 DSN 中按字面值传递，原生驱动不做 URL 解码，不要对 `MYSQL_PASSWORD` 做 URL 编码（否则会以编码后的字面值认证）；推荐用 `openssl rand -hex 24` 生成仅含字母数字的随机密码，避免 Compose/.env 插值与引号边界问题；生产经 HTTPS 访问时必须设置 `GF_JWT_COOKIESECURE=true`（本地纯 HTTP 试用为 `false`）。

## 前端环境变量

| 变量 | 文件 | 值 | 说明 |
|---|---|---|---|
| `VITE_GLOB_API_URL` | `web/apps/web-ele/.env.development` / `.env.production` | `/api/v1` | 接口前缀，须与后端一致 |
| `VITE_NITRO_MOCK` | `web/apps/web-ele/.env.development` | `false` | 关闭 Vben mock |
| `VITE_PORT` | `web/apps/web-ele/.env.development` | `5777` | 开发端口 |
| `VITE_BASE` | `web/apps/web-ele/.env.development` / `.env.production` | `/` | 静态资源基础路径 |
| `VITE_ROUTER_HISTORY` | `web/apps/web-ele/.env.production` | `hash` | 生产路由模式（hash 模式无需服务端 history 回退） |
| `VITE_APP_TITLE` | `web/apps/web-ele/.env.development` / `.env.production` | `Clavis` | 应用标题（HTML title 与登录页） |
| `VITE_APP_NAMESPACE` | `web/apps/web-ele/.env.development` / `.env.production` | `clavis-web-ele` | 本地存储与缓存命名空间前缀 |

开发代理：`web/apps/web-ele/vite.config.ts` 将 `/api` 代理到 `http://127.0.0.1:8000`（`changeOrigin: true`、`ws: true`），不读取环境变量；后端修改监听地址/端口时需同步修改代理目标。前端环境要求 Node `^22.18.0 || ^24.0.0`、pnpm `10.33.4`（`web/package.json` 的 `packageManager`，可用 corepack 或 `npx -y pnpm@10.33.4`）。开发/检查/构建命令见 [前端开发指南](./frontend.md)。

修改任何配置项后，请同步更新本文件与 `server/.env.example`（涉及 Compose 模板时同步 `deploy/.env.example` 与 `docs/deployment.md`）。
