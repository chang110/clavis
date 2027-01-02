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
| `app.syncApiOnStart` | `true` | 启动时自动同步路由到 `cl_api`（幂等，只增不删；阶段 3 接入） |

> 启动 HTTP 服务前必须设置 `jwt.secret`（`config.yaml` 或 `GF_JWT_SECRET`），否则 `config.Load` 报错退出；`db:init` 不校验该密钥。

## 环境变量与 `.env`

`server/.env.example` 是环境变量模板：复制为 `server/.env`（已被 `.gitignore` 忽略，禁止提交真实密钥），在 `server/` 目录执行 `go run main.go` 或 `go run main.go db:init` 时生效。

GoFrame 默认只在配置项缺省时回退环境变量，因此 Clavis 在 `internal/config.Load` 与 `dbinit.Run` 开头调用 `ApplyEnvOverrides`：读取当前目录 `.env`（不覆盖已存在的进程环境变量），并把 `GF_<配置路径>` 显式写入内存配置，优先级高于 `config.yaml`。命名规则为 `GF_` + 配置路径转大写、点号换成下划线（如 `database.default.link` → `GF_DATABASE_DEFAULT_LINK`）；只覆盖 `config.yaml` 已声明的叶子配置项。其余配置项同样按此 `GF_` 规则覆盖，不另造前缀。

| 环境变量 | 对应配置 | 示例 |
|---|---|---|
| `GF_SERVER_ADDRESS` | `server.address` | `:8000` |
| `GF_DATABASE_DEFAULT_LINK` | `database.default.link` | `sqlite::@file(./clavis.db)` |
| `GF_DATABASE_DEFAULT_DEBUG` | `database.default.debug` | `false` |
| `GF_JWT_SECRET` | `jwt.secret` | 随机长串 |
| `GF_REDIS_ADDRESS` | `redis.address` | `127.0.0.1:6379` |
| `GF_CORS_ALLOWORIGINS` | `cors.allowOrigins` | `https://app.example` |

环境变量示例见 `server/.env.example`；未列出的配置项同样可按上述 `GF_` 规则覆盖。

## 前端环境变量

| 变量 | 文件 | 值 | 说明 |
|---|---|---|---|
| `VITE_GLOB_API_URL` | `web/apps/web-ele/.env.development` / `.env.production` | `/api/v1` | 接口前缀，须与后端一致 |
| `VITE_NITRO_MOCK` | `web/apps/web-ele/.env.development` | `false` | 关闭 Vben mock |
| `VITE_PORT` | `web/apps/web-ele/.env.development` | `5777` | 开发端口 |

修改任何配置项后，请同步更新本文件与 `server/.env.example`。
