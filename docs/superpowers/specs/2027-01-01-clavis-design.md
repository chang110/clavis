# Clavis 设计文档

- 日期：2027-01-01
- 状态：已确认，待实现
- 仓库：https://github.com/chang110/clavis
- 协议：MIT

## 1. 定位与目标

Clavis 是一个开源的中后台管理框架（admin framework）：

- 后端：**GoFrame v2**（`github.com/gogf/gf/v2`，v2.10.x）
- 前端：**Vue Vben Admin 5.x**（`apps/web-ele`，Element Plus，Vue 3 + Vite + pnpm monorepo）
- 模块：`github.com/chang110/clavis`，仓库采用 `server/` + `web/` 并列的 monorepo 结构
- 协议：MIT

### 1.1 命名与原创性约束

本项目为原创实现，所有代码、表名、接口路径、权限码、配置项、文档均使用自有命名体系：

- 数据表统一前缀 `cl_`
- 权限码格式 `模块:资源:动作`（如 `system:user:create`）
- 登录态 Cookie 名 `clavis_refresh_token`
- 错误码分段与 JWT 声明均为本项目自定义（见 §4.2、§4.3）

仓库内的任何文件（代码、注释、提交信息、文档、README）**不得出现其他开源 admin 项目的名称、标识、命名习惯或被移植的文案**。

## 2. 范围（MVP）

### 2.1 首个里程碑交付

1. 仓库骨架：LICENSE(MIT)、THIRD_PARTY_NOTICES.md、README、Makefile、docker-compose、GitHub Actions CI
2. 后端底座：配置、启动命令、中间件（响应/鉴权/权限/CORS）、错误码、JWT、数据库访问、`db:init` 初始化与幂等种子数据
3. 后端模块：认证、用户、角色、菜单、API、字典、示例文章（`example`）
4. 前端集成：Vben 精简为 `web-ele` 单应用、对接后端认证与动态菜单、六个模块的管理页面、登录页
5. 测试：后端核心路径单元测试 + HTTP 冒烟测试；前端 typecheck + build
6. 文档：README（中/英）、CONTRIBUTING、docs/* 开发文档、CHANGELOG——与代码**同步更新**，规则见 §10

### 2.2 明确不做（留给后续里程碑）

代码生成器、文件上传与对象存储、操作/登录日志、多租户、数据权限（行级）、插件系统、消息/即时通讯、定时任务、监控面板。

## 3. 仓库结构

```
clavis/
├── server/                                  # GoFrame 后端（官方标准布局）
│   ├── api/
│   │   ├── auth/v1/                         # 登录/刷新/登出/权限码/用户信息
│   │   ├── system/v1/                       # 用户/角色/菜单/API/字典 入出参
│   │   └── example/v1/                      # 示例文章入出参
│   ├── internal/
│   │   ├── bootstrap/
│   │   │   └── seed/                        # 模块化种子数据（Go 实现，按模块一个文件）
│   │   ├── cmd/                             # 主命令（HTTP 服务） + db:init 子命令
│   │   │   └── router.go                    # 唯一的全站路由/中间件/模块注册处
│   │   ├── consts/                          # 常量、错误码
│   │   ├── controller/
│   │   │   ├── auth/
│   │   │   ├── system/
│   │   │   └── example/
│   │   ├── dao/                             # gf gen dao 生成
│   │   ├── logic/                           # 业务实现
│   │   ├── middleware/                      # CORS / RequestLog / Response / Auth / Permission
│   │   ├── model/
│   │   │   ├── do/                          # gf gen dao 生成
│   │   │   ├── entity/                      # gf gen dao 生成
│   │   │   └── *.go                         # 业务模型与出参模型
│   │   ├── service/                         # 服务接口（gf gen service 生成）
│   │   └── pkg/                             # jwt、password、menu 树构建、分页等工具
│   ├── manifest/
│   │   ├── config/config.yaml
│   │   └── sql/{mysql,sqlite}.sql           # 仅建表 DDL（幂等）；种子数据在 internal/bootstrap/seed
│   ├── hack/config.yaml                     # gf gen dao/service 配置
│   ├── main.go
│   ├── go.mod
│   └── Makefile
├── web/                                     # Vben Admin 5.7 monorepo（裁剪版）
│   ├── apps/web-ele/                        # 唯一保留的终端应用
│   ├── packages/                            # Vben 内核包（尽量不改）
│   ├── internal/                            # Vben 构建配置（尽量不改）
│   ├── pnpm-workspace.yaml
│   └── turbo.json / package.json / ...
├── deploy/
│   ├── docker-compose.yml                   # mysql + redis(可选) + server + web
│   ├── Dockerfile.server
│   ├── Dockerfile.web
│   ├── nginx.conf                           # 生产前端反代示例
│   └── .env.example                         # Compose 环境变量模板（占位值）
├── docs/
│   ├── superpowers/specs/2027-01-01-clavis-design.md   # 本设计文档
│   ├── superpowers/plans/                   # 实现计划
│   ├── architecture.md                      # 总体架构与请求/鉴权链路
│   ├── extension.md                         # 扩展指南：新增 API / 模块 / 页面 / 权限码 / 配置 / 错误码（§11）
│   ├── backend.md                           # 后端开发指南（分层约定、代码生成命令）
│   ├── frontend.md                          # 前端开发指南（新增页面/菜单步骤、Vben 约定）
│   ├── configuration.md                     # 配置项与环境变量说明
│   ├── database.md                          # 数据表结构与关系
│   ├── permissions.md                       # RBAC 模型与权限码清单
│   ├── development.md                       # 本地开发、测试、代码生成命令
│   ├── deployment.md                        # 部署指南（Docker、Nginx、生产注意）
│   └── roadmap.md                           # 路线图（MVP 后计划）
├── .github/
│   ├── workflows/ci.yml
│   ├── PULL_REQUEST_TEMPLATE.md
│   ├── ISSUE_TEMPLATE/{bug_report.yml,feature_request.yml}
│   └── copilot-instructions.md              # Copilot 自动读取的 AI 协作说明（指向 AGENTS.md）
├── scripts/
│   ├── check-docs.mjs                       # 文档链接、权限码一致性与文件头约定校验（CI docs-check）
│   └── check-deploy.mjs                     # 部署模板静态校验与 compose 配置解析（make deploy-check）
├── AGENTS.md                                # AI 协作总则：必读文档、硬性约定、命令、检查清单（§12）
├── CLAUDE.md                                # 指向 AGENTS.md（Claude Code 自动读取）
├── CHANGELOG.md                             # Keep a Changelog，起始 0.1.0
├── CONTRIBUTING.md                          # 贡献指南（分支/提交/测试/PR 流程）
├── LICENSE
├── README.md                                # 中文主文档
├── README.en.md                             # 英文简版
├── THIRD_PARTY_NOTICES.md                   # 第三方组件许可与版权声明
└── Makefile                                 # 根级便捷命令
```

### 3.1 Vben 裁剪清单

基线：Vben Admin v5.7.0（代码取 `v5.7.0` tag，不取 main 分支；保留上游目录 `packages/`、`internal/` 结构，便于后续同步上游）。

- 保留：`apps/web-ele`、`packages/`、`internal/`、根配置（`pnpm-workspace.yaml`、`turbo.json`、`package.json`、lint/style 配置）
- **必须保留**：`web/LICENSE`（Vben 上游 MIT 原文）、`internal/vite-config/src/plugins/license.ts`（构建时注入上游版权头）——详见 §9。注：基线 v5.7.0 未内置字体资源（`packages/@core/base/design/src/fonts/OFL.txt` 仅存在于上游 main 分支，v5.7.0 tag 中不存在）；若后续升级 Vben 引入字体资源，必须同时保留其 `OFL.txt`
- 删除：`apps/web-antd`、`apps/web-antdv-next`、`apps/web-naive`、`apps/web-tdesign`、`apps/backend-mock`、`playground`、`docs`、`apps/web-ele/src/views/demos`、`apps/web-ele/src/views/dashboard`（改用自有首页页面）
- 同步修改：从 `pnpm-workspace.yaml` 的 `packages` 列表移除 `docs`、`playground`；裁剪后重新生成并提交 `web/pnpm-lock.yaml`
- `web/README.md` 记录：上游基线版本与来源链接、许可证与版权声明、裁剪与修改清单、后续同步上游的方法
- 前端工程要求（以 Vben v5.7.0 tag 真实基线为准）：Node `^22.18.0 || ^24.0.0`，pnpm `10.33.4`（`web/package.json` 的 `packageManager` 字段，可用 `corepack enable` 或 `npx -y pnpm@10.33.4`；CI 固定 pnpm 10.33.4）

## 4. 后端设计

### 4.1 启动与配置

- 入口：`main.go` → `internal/cmd`（`gcmd`），两个子命令：
  - 默认 `main`：启动 HTTP 服务；启动时在路由绑定完成后、开始监听前按配置执行 API 记录同步（`app.syncApiOnStart: true`，见 §4.5、§11.7），未发现业务路由或同步失败则阻止启动
  - `db:init`：按当前数据库驱动的配置执行 `manifest/sql/<driver>.sql` 建表，再依次执行 `internal/bootstrap/seed` 中的模块种子（幂等，可重复执行）；失败时报错并非零退出（MySQL DDL 自动提交，无法整体回滚，修复后可幂等重跑）
- 中间件链顺序：`CORS → RequestLog → Response → Auth → Permission`（`CORS/RequestLog/Response` 通过 `s.Use` 全局挂载，覆盖未匹配路由、方法不允许与 panic；`Auth/Permission` 只挂 `/api/v1` 路由分组；`RequestLog` 位于 `Response` 外层以记录最终 HTTP 状态码；中间件均为工厂函数返回 `ghttp.HandlerFunc`）
- 配置 `manifest/config/config.yaml`：

```yaml
server:
  address: ":8000"
  openapiPath: "/api.json"
  swaggerPath: "/swagger"
logger:
  level: "all"
  stdout: true
database:
  default:
    link: "mysql:root:root@tcp(127.0.0.1:3306)/clavis?loc=Local&parseTime=true"
    debug: true
jwt:
  secret: ""
  accessExpire: 30m
  refreshExpire: 168h
  cookieName: "clavis_refresh_token"
  cookieSecure: false
redis:            # 可选；未配置 value 时使用本地 gcache
  address: ""
cors:
  allowOrigins: "http://localhost:5777,http://127.0.0.1:5777"
app:
  syncApiOnStart: true   # 启动时自动补齐 cl_api 中缺失的路由记录（幂等、只增不删）
```

- 本地开箱用 SQLite：`database.default.link: "sqlite::@file(./clavis.db)"`，驱动包 `github.com/gogf/gf/contrib/drivers/sqlite/v2`
- 生产用 MySQL 8：驱动包 `github.com/gogf/gf/contrib/drivers/mysql/v2`
- 数据库访问全部通过 GoFrame ORM（`g.DB()`/`dao`），不写方言 SQL（两份 `manifest/sql` 仅用于初始化）
- 环境变量覆盖：`GF_` 前缀对应配置路径（点号转下划线并大写，如 `GF_DATABASE_DEFAULT_LINK`）；由于 GoFrame 默认只在配置缺省时回退环境变量，启动与 `db:init` 时由 `internal/config.ApplyEnvOverrides` 显式加载 `server/.env`（不覆盖已有进程环境变量）并把 `GF_*` 写入配置，详见 `docs/configuration.md` 与 `server/.env.example`
- 跨域：`cors.allowOrigins` 逗号分隔；显式列出的来源回显 `Origin`、设置 `Vary: Origin` 并发送 `Access-Control-Allow-Credentials: true`（refresh token Cookie 必需）；`*` 仅设置 `Access-Control-Allow-Origin: *`，不发送 credentials，需要跨域 Cookie 时必须显式列出来源
- `jwt.secret` 必填且至少 32 字节，拒绝空值、`change-me-in-production` 等公开占位值与过短密钥；可用 `openssl rand -hex 32` 生成，通过 `GF_JWT_SECRET` 或 `server/.env` 注入，否则启动失败

**Go 版本**：GoFrame v2.10.x 要求 Go ≥ 1.25，`server/go.mod` 声明 `go 1.25.0`；本地 go 1.23 通过 `GOTOOLCHAIN=auto` 自动下载工具链，CI 固定 Go 1.25。

### 4.2 响应体、错误码与 HTTP 状态

成功与错误统一结构（与 GoFrame 默认处理器和 Vben 默认响应拦截器一致）：

```json
{ "code": 0, "message": "ok", "data": {} }
```

错误码分段（`internal/consts/code.go`，基于 `gcode.New`）：

| 错误码段 | 含义 | HTTP 状态 |
|---|---|---|
| `0` | 成功 | 200 |
| `40000`+ | 参数校验失败/请求非法 | 400 |
| `40100` | 未认证：缺少/过期/无效的 access token | 401 |
| `40300` | 已认证无权限（API 或角色不满足） | 403 |
| `40400` | 资源不存在 | 404 |
| `50000` | 服务内部错误 | 500 |
| `1xxxx` | 业务错误（如用户名已存在、不能删除内置角色） | 200 |

- `Response` 中间件统一包装 handler 的返回值与错误，按错误码映射 HTTP 状态码（Vben 的 token 刷新依赖 HTTP 401）；错误响应 `data` 恒为 `null`，不携带 handler 的部分返回值；5xx 对外只返回通用中文文案，完整错误写服务端日志
- 框架层或 handler 写入的非 200 状态（未匹配路由、方法不允许、5xx 等）先于「原始响应跳过包装」归一化为统一错误码与 JSON；只有 handler 已写出的 200 原始响应才跳过包装
- 校验错误由 GoFrame `v:` 标签产生，中间件统一转换为 `40000` + 中文 message
- 未捕获 panic 由 GoFrame recover 中间件兜底，返回 `50000`
- **例外**：`POST /auth/refresh` 不经过响应包装，直接返回新的 accessToken 字符串（Vben `baseRequestClient` 的 `resp.data` 用法约定）

### 4.3 认证（JWT 双 token）

- 登录 `POST /api/v1/auth/login`：校验 username + 密码（bcrypt），成功返回 `{accessToken}` 并下发 HttpOnly Cookie `clavis_refresh_token`（Path=`/api/v1/auth`，SameSite=Lax，`HttpOnly`，`Secure` 由配置控制，有效期 7 天）
- access token：HS256，30 分钟，载荷 `{uid, username, roles[], jti, exp, iat}`，请求头 `Authorization: Bearer <token>`（`roles[]` 仅保留兼容/审计，授权以实时角色为准）
- Auth 中间件在验证签名/有效期/类型/黑名单后，实时查询 `cl_user`（未软删且 `status=1`）并从 `cl_user_role` JOIN `cl_role(status=1)` 加载启用角色写入上下文；用户禁用/软删或角色变更立即生效
- `POST /api/v1/auth/refresh`：从 Cookie 读取 refresh token 校验 → 原子消费旧 refresh jti（gcache 加锁 / Redis `SET NX EX`，并发重放仅一个成功）→ 轮换并返回新 access token 字符串；失败返回 HTTP 401
- `POST /api/v1/auth/logout`（公开接口，不要求有效 access token）：当前 refresh token 与可解析的 access token 加入黑名单，全部成功后清 Cookie；access token 缺失/失效时仍凭 refresh Cookie 撤销会话并清 Cookie；可解析令牌吊销失败返回错误并保留 Cookie
- 前端登出仅在后端调用成功后清空本地状态并跳转登录页；失败时提示并保留本地状态与 Cookie，避免假登出
- `GET /api/v1/user/info` 的 `homePath` 取当前角色首个可访问的页面路径（跳过无 component 目录与隐藏节点自身，但仍遍历隐藏节点的可见子节点；子绝对路径覆盖父路径），无可见页面时回退 `/dashboard/index`；前端登录后跳转该路径，`preferences.ts` 的 `defaultHomePath` 仅兜底
- 黑名单（jti 集合）默认存本地 `gcache`；配置了 `redis.address` 时自动改用 Redis，重启不丢
- 密码策略：bcrypt(cost=10)，6–64 个字符且 UTF-8 编码不超过 72 字节（bcrypt 上限，超限返回 `40000`）；种子管理员 `admin / 123456`（README 提示首次登录后修改）
- 令牌失效（401）时前端自动刷新并重放请求，刷新失败则登出（Vben 内置流程）

### 4.4 授权（RBAC）

- 模型：`用户 --(多对多)--> 角色 --(多对多)--> 菜单(含按钮) / API`
- 内置角色 `super_admin`/`admin`/`user`：均不可删除、不可修改 code；`super_admin` 不可禁用，绕过所有权限判定（要求用户实时启用且绑定启用角色）；内置管理员账号 `admin` 不可删除、不可禁用，且不可移除其 `super_admin` 绑定
- 权限中间件：按 `(HTTP method, 路由模板)` 匹配 `cl_api` 记录（模板取自处理器注册路由 `r.GetServeHandler().Handler.Router.Uri`，如 `/api/v1/system/users/{id}`，与 `cl_api.path` 存储形式一致）；取当前用户所有角色绑定的 API 集合，命中放行；未登记或未绑定任何 API 的受保护路径默认拒绝（`40300`，fail-closed），仅 `loginOnlyRoutes` 白名单与 `super_admin` 例外；命中失败返回 `40300`
- 公开接口（无需登录）：`POST /auth/login`、`POST /auth/refresh`、`POST /auth/logout`（`Auth` 按 HTTP 方法 + 完整路由模板匹配；登出无有效 access token 时仍可凭 refresh Cookie 撤销并清 Cookie），以及不在 `/api/v1` 分组内的 `/api.json`、`/swagger`；其余 `/api/v1/**` 均需登录
- 权限码：`cl_menu.permission`（按钮与菜单均可携带），`GET /auth/codes` 汇总当前用户所有可用菜单的 `permission` 去重返回 `string[]`
- 前端按钮级控制：`v-access:code="'system:user:create'"`
- 权限码命名：`system:user:list|create|update|delete|reset-password`、`system:role:list|create|update|delete|assign`、`system:menu:list|create|update|delete`、`system:api:list|create|update|delete|sync`、`system:dict:list|create|update|delete`、`example:article:list|create|update|delete`
  - `system:user:update` 同时覆盖启用/禁用（`PUT /system/users/{id}/status`）
  - `system:role:assign` 同时覆盖分配菜单与分配 API
  - `system:dict:*` 同时覆盖字典类型与字典数据
- API 同步：`POST /api/v1/system/apis/sync` 扫描已注册路由表，按 `(method, path)` 补齐缺失的 `cl_api` 记录（不删除已有记录），返回新增数量

### 4.5 接口清单（前缀 `/api/v1`）

认证与当前用户：

| 方法 | 路径 | 说明 |
|---|---|---|
| POST | `/auth/login` | 登录，返回 `{accessToken}` |
| POST | `/auth/refresh` | 刷新 access token（返回纯字符串） |
| POST | `/auth/logout` | 登出（公开接口），清 Cookie、拉黑令牌 |
| GET | `/auth/codes` | 当前用户权限码 `string[]` |
| GET | `/user/info` | `{userId, username, realName, avatar, email, phone, roles, desc, homePath, createdAt}` |
| PUT | `/user/profile` | 更新当前用户昵称/头像/邮箱/手机号（登录即可），返回最新 `UserInfo` |
| PUT | `/user/password` | 校验原密码后修改当前用户密码（登录即可），返回 `{}` |
| GET | `/menu/all` | 当前用户菜单树（Vben 后端路由结构） |
| GET | `/system/stats` | 首页统计 `{userCount, roleCount, menuCount, apiCount, articleCount}`（登录即可访问） |

系统管理（RESTful）：

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/system/users` | 分页列表（`page, pageSize, keyword, status, roleId`） |
| GET | `/system/users/{id}` | 详情（含 roleIds） |
| POST | `/system/users` | 新增（username/password/nickname/email/phone/status/remark/roleIds） |
| PUT | `/system/users/{id}` | 更新（不含密码；可更新 roleIds；不可禁用内置管理员） |
| DELETE | `/system/users/{id}` | 删除（软删除；不可删除自己与内置管理员） |
| PUT | `/system/users/{id}/password` | 重置密码 `{password}` |
| PUT | `/system/users/{id}/status` | 启用/禁用 `{status}`（不可禁用内置管理员） |
| GET | `/system/roles` | 分页列表（`page, pageSize, keyword, status`） |
| GET | `/system/roles/{id}` | 详情 |
| POST | `/system/roles` | 新增 |
| PUT | `/system/roles/{id}` | 更新（内置角色不可改 code，`super_admin` 不可禁用） |
| DELETE | `/system/roles/{id}` | 删除（内置角色不可删） |
| GET | `/system/roles/{id}/menus` | 已绑定菜单 id 列表 |
| PUT | `/system/roles/{id}/menus` | 覆盖绑定菜单 `{menuIds}` |
| GET | `/system/roles/{id}/apis` | 已绑定 API id 列表 |
| PUT | `/system/roles/{id}/apis` | 覆盖绑定 API `{apiIds}` |
| GET | `/system/menus` | 菜单树（`keyword, status` 过滤） |
| GET | `/system/menus/{id}` | 详情 |
| POST | `/system/menus` | 新增 |
| PUT | `/system/menus/{id}` | 更新 |
| DELETE | `/system/menus/{id}` | 删除（有子节点时拒绝） |
| GET | `/system/apis` | 分页列表（`page, pageSize, keyword, method, group`） |
| POST | `/system/apis` | 新增 |
| PUT | `/system/apis/{id}` | 更新 |
| DELETE | `/system/apis/{id}` | 删除 |
| POST | `/system/apis/sync` | 手动触发：从已注册路由同步缺失的 API 记录（启动时由 `app.syncApiOnStart` 自动执行同逻辑） |
| GET | `/system/dict-types` | 字典类型分页列表 |
| POST/PUT/DELETE | `/system/dict-types[/{id}]` | 字典类型增改删 |
| GET | `/system/dict-data` | 字典数据分页列表（`typeCode, keyword`） |
| POST/PUT/DELETE | `/system/dict-data[/{id}]` | 字典数据增改删 |
| GET | `/system/dicts/{typeCode}` | 按类型取启用字典数据（前端下拉用，登录即可） |

示例模块：

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/example/articles` | 分页列表（`page, pageSize, keyword, category, status`） |
| GET | `/example/articles/{id}` | 详情 |
| POST | `/example/articles` | 新增 |
| PUT | `/example/articles/{id}` | 更新 |
| DELETE | `/example/articles/{id}` | 删除（软删除） |

分页请求参数统一 `page`（默认 1）、`pageSize`（默认 20，最大 100）；分页响应统一 `{list, total, page, pageSize}`。

### 4.6 菜单与前端路由

后端 `/menu/all` 直接返回 Vben 后端模式所需的路由树（`RouteRecordStringComponent[]`）：

```json
[
  {
    "name": "System",
    "path": "/system",
    "redirect": "/system/user",
    "meta": { "icon": "lucide:settings", "order": 10, "title": "系统管理" },
    "children": [
      {
        "name": "SystemUser",
        "path": "user",
        "component": "/system/user/index",
        "meta": { "icon": "lucide:users", "title": "用户管理", "keepAlive": true }
      }
    ]
  }
]
```

约定：

- `component` 使用 `/模块/页面/index`（Vben 归一化后映射到 `web/apps/web-ele/src/views/<path>.vue`）；外链使用 `IFrameView`
- `meta.title` 取 `cl_menu.name`；前端 `api/core/menu.ts` 通过 `MENU_TITLE_KEYS` 把内置 10 个菜单名映射为 `menu.*` i18n key 并随中英文切换（侧边栏、面包屑、角色菜单树一致）；自定义菜单/未命中项原样显示 `meta.title`，`cl_menu` 暂无多语言标题字段（已知限制，见 §7 阶段 4 说明）
- `meta` 可选字段：`icon, order, affixTab, keepAlive, hideInMenu, menuVisibleWithForbidden`
- 菜单排序按 `order_no`，`status=0` 的菜单不返回
- 用户菜单 = 其所有启用角色的菜单并集；`super_admin` 返回全部启用菜单

### 4.7 数据模型（`cl_` 前缀）

| 表 | 关键字段 |
|---|---|
| `cl_user` | `id`, `username`(uk), `password`, `nickname`, `avatar`, `email`, `phone`, `status`(1启用/0禁用), `remark`, `created_at`, `updated_at`, `deleted_at` |
| `cl_role` | `id`, `code`(uk), `name`, `sort`, `status`, `remark`, `created_at`, `updated_at` |
| `cl_user_role` | `id`, `user_id`, `role_id`（uk: user_id+role_id） |
| `cl_menu` | `id`, `parent_id`, `type`(`catalog`/`menu`/`button`), `name`(路由名, uk), `path`, `component`, `redirect`, `icon`, `order_no`, `permission`, `status`, `hidden`, `keep_alive`, `affix_tab`, `forbidden_visible`, `created_at`, `updated_at` |
| `cl_role_menu` | `id`, `role_id`, `menu_id`（uk: role_id+menu_id） |
| `cl_api` | `id`, `name`, `method`, `path`, `group`, `remark`, `created_at`, `updated_at`（uk: method+path） |
| `cl_role_api` | `id`, `role_id`, `api_id`（uk: role_id+api_id） |
| `cl_dict_type` | `id`, `code`(uk), `name`, `status`, `remark`, `created_at`, `updated_at` |
| `cl_dict_data` | `id`, `type_code`, `label`, `value`, `sort`, `status`, `remark`, `created_at`, `updated_at`（uk: type_code+value） |
| `cl_example_article` | `id`, `title`, `category`, `status`, `author`, `content`, `created_at`, `updated_at`, `deleted_at` |

MySQL 与 SQLite 各维护一份建表脚本 `manifest/sql/mysql.sql`、`manifest/sql/sqlite.sql`（**只含 DDL**，`CREATE TABLE IF NOT EXISTS`，幂等）。种子数据不用 SQL 文件，见 §4.8 与 §11.7。

### 4.8 种子数据

**实现方式**：种子用 Go 代码写在 `internal/bootstrap/seed/`，**每个模块一个文件**（如 `seed_system.go`、`seed_example.go`、`seed_core.go`），导出 `func Seed<Module>(ctx context.Context) error`（如 `SeedSystem`），在 `internal/bootstrap/seed/seed.go` 的有序清单 `All`（`[]seed.Module{{Name, Seed}}`）中登记；由 `db:init` 按序执行。全部幂等：按唯一键（`code`、`name`、`method+path`、`username`）判断记录是否已存在，存在则跳过。新增模块只需在自己的 seed 文件里定义菜单/按钮权限/字典，并在 `All` 中登记（见 §11.7）。

**内容**：

- 用户：`admin / 123456`（昵称「超级管理员」，绑定 `super_admin`）
- 角色：`super_admin`（超级管理员，内置）、`admin`（管理员）、`user`（普通用户）
- 菜单树：
  - 首页：目录 `Dashboard`（`/dashboard`，redirect `/dashboard/index`）→ 概览 `DashboardHome`（path `index`，component `/dashboard/index`，affix，页面文件 `views/dashboard/index.vue`）
  - 系统管理 `/system` → 用户管理 `/system/user/index`、角色管理 `/system/role/index`、菜单管理 `/system/menu/index`、接口管理 `/system/api/index`、字典管理 `/system/dict/index`（每个页面下挂对应按钮权限节点，含 permission）
  - 示例管理 `/example` → 文章管理 `/example/article/index`
- API：不必手工在 seed 中列全量——服务启动时 `syncApiOnStart` 会按已注册路由自动补齐 `cl_api` 记录（按 `(method, path)` 唯一键）；`db:init` 之后首次启动即完成同步，也可调用 `POST /api/v1/system/apis/sync` 手动补齐
- 字典：`article_category`（技术/产品/随笔）、`common_status`（启用/禁用）
- 示例文章：3 条数据

### 4.9 日志与可观测性

- 请求日志中间件：method、path、状态码、耗时、请求 ID（写入 glog，结构化）
- 业务错误记录 warn，内部错误记录 error 与堆栈
- `/api.json` 与 `/swagger` 暴露 GoFrame 自动生成的 OpenAPI 文档（受配置开关控制，生产可关闭）

## 5. 前端设计（`web/apps/web-ele`）

### 5.1 配置改动

- `src/preferences.ts` 覆盖：`app.accessMode: 'backend'`、`app.enableRefreshToken: true`、`app.name: 'Clavis'`、`app.defaultHomePath: '/dashboard/index'`、`app.defaultAvatar: '/clavis-avatar.svg'`、`logo.source: '/clavis-logo.svg'`、`app.enableCheckUpdates: false`、版权信息 `companyName: 'Clavis'`/`enable: false`；不覆盖 `theme.mode`，默认跟随 Vben 默认深色主题（与官方演示站一致），顶栏切换主题通过偏好持久化
- `.env.development`：`VITE_GLOB_API_URL=/api/v1`、`VITE_NITRO_MOCK=false`
- `.env.production`：`VITE_GLOB_API_URL=/api/v1`
- Vite dev 代理：`/api` → `http://127.0.0.1:8000`（保留路径前缀，后端路由即 `/api/v1/...`）
- 删除 `src/views/demos`、`src/router/routes/modules/vben.ts`（上游演示路由）、`src/views/_core/about`、`src/views/_core/profile` 与 demos 语言包等演示/个人中心残留
- 安全基线（阶段 4 已落地）：生产构建移除第三方统计脚本与运行时 `window` 配置注入（`_app.config.js` / `_VBEN_ADMIN_PRO_APP_CONF_`），移除 `SecureLS`（Pinia 持久化直接使用 `localStorage`）；登录与刷新请求均设置 `withCredentials: true`
- 国际化（阶段 4 修复）：`apps/web-ele/src/locales/langs/{zh-CN,en-US}/` 增加 `menu.json`、`page.json` 等语言包，页面/布局/表头/按钮/弹窗/校验/提示统一 `$t(...)`；`api/core/menu.ts` 的 `MENU_TITLE_KEYS` 映射内置菜单标题；修正 `packages/@core/preferences/src/preferences.ts` 合并顺序为「显式 overrides > 本地缓存 > 默认值」，语言、主题等偏好刷新与直达 URL 后保留
- 偏好设置（按上游最新 `main` 同步）：顶栏齿轮打开 Vben 偏好设置抽屉（外观/布局/快捷键/通用），支持小部件位置（顶栏/用户下拉窗/不显示）与拖拽排序、顶栏/下拉窗锁屏与退出登录、标签页风格、全局 `Esc` 关闭弹窗/抽屉（默认关闭）、侧边栏按钮状态同步、复制/重置偏好与清空缓存退出登录；偏好实时预览并持久化到本地存储

### 5.2 API 层

- `src/api/core/*` 保持 Vben 约定（`/auth/login`、`/auth/refresh`、`/auth/logout`、`/auth/codes`、`/user/info`、`/user/profile`、`/user/password`、`/menu/all`），调整 `refreshTokenApi` 的类型为返回字符串（匹配后端纯字符串返回），登录/刷新/登出请求均设置 `withCredentials: true` 以携带 refresh Cookie；`getUserInfoApi` 返回含 `email`/`phone`/`createdAt` 的完整资料，新增 `updateProfileApi`、`updatePasswordApi`
- 新增：
  - `src/api/system/user.ts`、`role.ts`、`menu.ts`、`api.ts`、`dict.ts`
  - `src/api/example/article.ts`
  - 类型定义放各文件内 `namespace`，与后端字段一一对应

### 5.3 页面

| 页面 | 路径 | 功能 |
|---|---|---|
| 登录 | `/auth/login`（Vben 内置） | 账号密码登录；隐藏二维码/注册/手机登录入口 |
| 个人中心 | `/profile`（核心路由，登录后访问） | 用户下拉菜单「个人中心」入口；Vben `Profile` 布局，基本设置（昵称/邮箱/手机号/头像/注册时间）、安全设置（密码/手机/邮箱绑定状态）、修改密码（校验原密码与两次输入一致） |
| 首页 | `/dashboard/index` | 欢迎卡片（头像/欢迎语/星期与日期）+ 统计卡片（用户数/角色数/菜单数/API 数/文章数，数据来自 `GET /system/stats`） |
| 用户管理 | `/system/user` | VxeGrid 搜索（关键字/状态）与分页、新增/编辑抽屉（角色多选）、重置密码抽屉、状态开关、删除 |
| 角色管理 | `/system/role` | VxeGrid 列表 + 新增/编辑抽屉、分配菜单权限（树形勾选）、分配 API 权限（表格多选）、删除（内置角色不可删） |
| 菜单管理 | `/system/menu` | VxeGrid 树形表格、新增/编辑抽屉（目录/菜单/按钮类型切换，字段联动显隐）、新增子节点、删除 |
| 接口管理 | `/system/api` | VxeGrid 搜索与分页 + 新增/编辑抽屉、删除、一键同步 |
| 字典管理 | `/system/dict` | 左侧字典类型 VxeGrid + 右侧字典数据 VxeGrid 联动（`cellClick` 切换），类型/数据抽屉增删改 |
| 文章管理 | `/example/article` | VxeGrid 列表 + 分类筛选（字典 `article_category`）、新增/编辑抽屉、删除 |

- 所有页面使用 Vben 官方演示站风格：`Page` + `useVbenVxeGrid`（搜索表单/工具栏/分页/列设置）+ `useVbenDrawer` + `useVbenForm` 抽屉，页面拆分为 `index.vue` + `data.ts` + `modules/*.vue`；按钮使用 `v-access:code` 控制；`adapter/vxe-table.ts` 提供 `CellTag`/`CellSwitch`/`CellOperation` 渲染器，表格交互事件（如字典 `cellClick`）放在 `useVbenVxeGrid` 顶层 `gridEvents`
- 请求失败提示直接使用后端 `message`
- 用户信息菜单区展示昵称/头像，支持退出登录；`logoutApi` 使用 `baseRequestClient` 并附带 `Authorization: Bearer <access>`
- 落地说明（阶段 4）：以上 8 个页面及首页/登录页均已落地；角色分配菜单/接口后端分别返回 `{menuIds}` / `{apiIds}`，前端按包装对象解包；按钮权限码见 `docs/frontend.md`（共 27 个与种子一致）；内置菜单/面包屑标题通过 `MENU_TITLE_KEYS` 本地化为 `menu.*`（中英文切换），自定义菜单显示 `cl_menu.name` 原值，菜单模型暂无多语言标题字段

## 6. 测试与 CI

### 6.1 后端测试（`server/**/*_test.go`）

使用 SQLite 内存库 + 真实路由与中间件启动测试实例，覆盖：

1. 登录成功/密码错误/账号禁用
2. `/auth/codes`、`/user/info`、`/menu/all` 结构与数据正确
3. 未带 token 访问受保护接口返回 HTTP 401 + `code=40100`
4. access token 过期/无效 → 401；`/auth/refresh` 用有效 Cookie 换取新 token 并轮换；refresh 失效 401
5. 无权限角色访问未绑定 API → HTTP 403 + `code=40300`；绑定后放行
6. 用户/角色/菜单/API/字典/文章 CRUD 正常路径 + 关键异常路径（重复用户名、删除内置角色、删除含子节点菜单）
7. 权限分配：给角色绑定菜单与 API 后 `codes` 与访问权限即时生效
8. `db:init` 幂等：连续执行两次种子不重复

### 6.2 前端校验

- `pnpm check:type`（= `turbo run typecheck`）
- `pnpm build:ele`（= `pnpm run build --filter=@vben/web-ele`）
- 不做前端单测（MVP 范围）

### 6.3 CI（`.github/workflows/ci.yml`）

- job `server`：setup-go 1.25 → `go vet ./...` → `go test ./...` → `go build ./...`（工作目录 `server`）
- job `web`：setup-node 24 + pnpm 10.33.4（`pnpm/action-setup@v4`，缓存 `web/pnpm-lock.yaml`）→ `pnpm install --frozen-lockfile` → `pnpm check:type`（= `turbo run typecheck`）→ `pnpm build:ele`（= `pnpm run build --filter=@vben/web-ele`）（工作目录 `web`）
- job `license-check`：校验根 `LICENSE`、`web/LICENSE`（与上游 Vben 原文一致）、`THIRD_PARTY_NOTICES.md`、`web/README.md` 存在且非空（§9.2）
- job `docs-check`：运行 `scripts/check-docs.mjs`，校验 Markdown 相对链接、必需文档存在且非空、`docs/permissions.md` 权限码与种子 SQL 一致（§10.5）；随后运行 `make deploy-check`（`scripts/check-deploy.mjs` 校验部署模板关键契约，检测到 Docker 时执行 `docker compose -f deploy/docker-compose.yml --env-file deploy/.env.example config -q`）

### 6.4 端到端验收（手动 + 冒烟脚本）

1. `cd server && go run main.go db:init`（SQLite 默认配置）或 MySQL 后执行
2. `go run main.go` 启动 8000 端口
3. `cd web && pnpm install && pnpm dev:ele` 启动 5777 端口
4. 浏览器登录 `admin / 123456` → 进入首页 → 各菜单可访问
5. 新建角色（绑定 `System`/`SystemUser` 菜单与只读按钮 `SystemUserList`，即权限码 `system:user:list`，并仅绑定 `GET /api/v1/system/users` API）→ 新建用户绑定该角色 → 登录该用户：菜单只显示用户管理、无新增按钮、直接请求新增接口返回 403
6. `curl` 冒烟脚本（`server/hack/smoke.sh`）：登录 → 取 codes → 列表 → 建文章 → 删文章，全部成功
7. 阶段 4 自动化 UI 冒烟已用 Playwright（Chromium）在临时 SQLite 库上完成：登录 → 首页 5 项统计非 0 → 用户（新增/编辑/重置密码/启停用/删除）→ 角色（创建/分配菜单/分配接口/删除）→ 菜单（目录/菜单/按钮新增、权限码 `/auth/codes` 校验、删除）→ 接口（分页/同步/新增/搜索/编辑/删除）→ 字典（类型/数据增改删、删除级联提示）→ 文章（新增/编辑/删除），六组均通过、无控制台错误与 500；临时库端口使用 `GF_SERVER_ADDRESS=127.0.0.1:18000`（避开被占用的 8000），冒烟后清理临时配置与临时库；并补充回归：角色分配菜单仅含只读子按钮的父菜单回显只勾选叶子、保存不授予写按钮权限，生产构建无统计脚本/运行时配置注入/SecureLS/演示路由残留，角色菜单只读叶子回显、生产构建与版本文档校验通过
8. 阶段 5 自动化验收：`server/internal/cmd/acceptance_test.go` 的 `TestAcceptanceReadonlyRole` 以真实 HTTP + 临时 SQLite 覆盖第 5 步：只读角色绑定 `System`/`SystemUser` 菜单、`SystemUserList` 只读按钮与 `GET /api/v1/system/users` API；断言 `/auth/codes` 仅返回 `system:user:list`、`/menu/all` 仅返回用户管理路由树、列表接口 200、写接口与未授权接口 403/40300 且未创建数据；真实环境 `db:init` 两次幂等、`smoke.sh` 通过、Playwright 浏览器验收（管理员 7 个菜单页面与只读角色用户管理页）通过；验收发现并修复只读角色固定跳转 `/dashboard/index` 导致 404 的问题：`user/info.homePath` 改为动态首页路径（缺省 `/dashboard/index`），前端用户页在无 `system:role:list` 时跳过角色列表请求；结果见阶段 5 计划。

## 7. 实现顺序

每个阶段都必须**同步产出/更新对应文档**（同提交），文档不是收尾阶段才补的（规则见 §10）。

| 阶段 | 代码内容 | 同步产出/更新的文档 | 完成标准 |
|---|---|---|---|
| 1 | 仓库骨架：Makefile、CI | `LICENSE`、`THIRD_PARTY_NOTICES.md`（初版）、`README.md`+`README.en.md`（骨架版）、`CONTRIBUTING.md`、`CHANGELOG.md`（Unreleased 段）、PR/Issue 模板、CI 合规与文档检查、**`AGENTS.md` / `CLAUDE.md` / `.github/copilot-instructions.md`（AI 协作约定，§12）** | 目录齐全，CI 可跑，合规与文档检查通过 |
| 2 | server 底座：配置、cmd、中间件、错误码、JWT、dao/entity、`db:init`、DDL（mysql+sqlite）、Go 种子框架 | `docs/architecture.md`（后端分层/中间件/鉴权链路）、`docs/configuration.md`、`docs/database.md`、`docs/development.md`（环境/启动/db:init）、`CHANGELOG.md`；关键文件头约定注释（`router.go`、`seed.go`、`config.yaml`、两份 DDL、`consts/code.go`、`middleware/*`） | `go run main.go db:init` 成功且幂等，服务启动；文档中的命令实测可跑 |
| 3 | server 业务：auth/user/role/menu/api/dict/example | `docs/extension.md`（新增 API/模块流程，用 example 模块作为实证范例）、`docs/backend.md`、`docs/permissions.md`（RBAC 模型与权限码清单）、`docs/database.md`/`configuration.md` 随实现校对、`CHANGELOG.md`；`seed_<module>.go`、`api/<module>/v1/*.go` 文件头约定 | 冒烟脚本全绿 |
| 4 | web 集成：Vben 裁剪、配置改动、API 层、页面、菜单对齐 | `docs/frontend.md`、`web/README.md`、README 快速开始完善、`docs/permissions.md`（前端按钮权限码）、`CHANGELOG.md`；前端关键文件头约定（`preferences.ts`、`router/access.ts`、`api/request.ts`、`api/system/*`、页面模板） | 登录进入后台，各页面可 CRUD |
| 5 | 测试补齐 + 端到端验收 | 全部文档随实现校对；`CHANGELOG.md` 整理 `0.1.0` 内容 | `go test ./...` 全绿，`pnpm check:type && pnpm build:ele` 通过，人工验收 §6.4 |
| 6 | deploy 模板（`deploy/docker-compose.yml`、`Dockerfile.server`、`nginx.conf`） + 文档收口复核 | `docs/deployment.md`、`docs/roadmap.md`、README 中英文定稿、CONTRIBUTING 完整、`CHANGELOG.md` 发布 `0.1.0` | 新人照 README 从零跑起项目，docs 无过期内容 |

> 阶段 4 已落地：Vben 裁剪为 `web-ele`、偏好/环境/代理、API 层、8 个页面与 Playwright 浏览器冒烟均已完成；`web` CI job（pnpm 10.33.4）与 `web/LICENSE` 许可证校验已启用；生产构建安全基线（移除统计脚本、运行时配置注入与 SecureLS）、删除上游演示路由/About/Profile、角色菜单只读叶子回显与 Node/pnpm 版本文档口径已同步校验；内置菜单标题已通过 `MENU_TITLE_KEYS` 支持中英文，自定义菜单仍按 `cl_menu.name` 原值显示（无多语言标题字段），偏好合并顺序已修正为刷新后保留语言等选择。
> 阶段 5 已落地：设计 §6.4 第 5 步只读角色场景由 `TestAcceptanceReadonlyRole` 自动化覆盖（含 `homePath=/system/user` 断言）；文档按实现校对（配置行为标题、只读角色菜单/权限码说明、开发测试说明与路线图进度），`CHANGELOG.md` 的 `Unreleased` 整理阶段 5 条目（0.1.0 正式发布与部署模板留阶段 6）；真实 `db:init` 两次幂等、`smoke.sh` 与浏览器验收（管理员全页面 + 只读角色只读菜单/403）通过；验收缺陷已修复：`user/info.homePath` 动态取首个可访问页面路径、用户页无 `system:role:list` 不请求角色列表；记录见 `docs/superpowers/plans/2027-01-02-05-acceptance.md`。
> 阶段 6 已落地：新增 `deploy/` Docker Compose 模板（MySQL 8 + 可选 Redis + server + Nginx web）、`Dockerfile.server`/`Dockerfile.web`、`.env.example` 与 `scripts/check-deploy.mjs`（`make deploy-check` 接入 CI `docs-check`）；`docs/deployment.md` 按实况重写，README/CONTRIBUTING/开发/配置/路线图/设计说明完成 0.1.0 定稿，`CHANGELOG.md` 归档 `0.1.0`（2027-01-02）；容器实栈与干净克隆走查通过（结果记录在阶段 6 计划），走查修复 Compose 入口/健康检查代理、Nginx 动态解析上游与 Dockerfile 外部 syntax 依赖，并同步部署文档与部署校验脚本。

## 8. 关键决策记录

| 决策 | 选择 | 理由 |
|---|---|---|
| 仓库布局 | `server/` + `web/` 并列 | Go 与 pnpm 工具链边界清晰 |
| 数据库 | MySQL 8 为主 + SQLite 可选 | SQLite 便于本地开箱与测试；SQL 全走 ORM |
| 权限引擎 | 自实现 RBAC（用户→角色→菜单/API） | 轻量、模型直观、无额外依赖 |
| 登录态 | JWT access + HttpOnly Cookie refresh，Redis 可选黑名单 | 无状态校验为主，支持强制下线与刷新轮换 |
| 响应体 | `{code, message, data}`，code=0 成功 | 与 GoFrame 默认处理器、Vben 默认拦截器一致 |
| API 风格 | `/api/v1` + RESTful 资源路径 | 语义清晰，便于 OpenAPI 生成与后续扩展 |
| 菜单路由 | 后端菜单树驱动（Vben backend 模式） | 菜单可运行时配置 |
| 前端基线 | Vben Admin 5.7.0 裁剪为 `web-ele` | 保留上游内核，便于升级 |
| 版权合规 | 保留上游 LICENSE 与版权声明、维护 `THIRD_PARTY_NOTICES.md`、CI 校验 | 遵循 MIT 的声明保留义务（§9） |
| 文档同步 | 文档与代码同提交 + 阶段 Gate + CI 文档检查 | 开源项目交付质量的一部分，避免文档腐化（§10） |
| AI 可读性 | `AGENTS.md` 权威入口 + 关键文件头「约定」注释 + CI 校验 | 让后来的 AI/开发者就地读到约定，按规范扩展（§12） |

## 9. 许可证与版权合规

本项目基于两个 MIT 协议的开源框架构建：**GoFrame** 与 **Vue Vben Admin**。MIT 协议要求在软件及重要部分的副本中保留版权声明与许可声明，因此按下列规则执行。

### 9.1 许可矩阵

| 组件 | 许可证 | 版权声明（原文） | 引入方式 | 合规要求 |
|---|---|---|---|---|
| GoFrame v2 | MIT | `Copyright (c) 2017 GoFrame Team https://goframe.org` | `go.mod` 依赖，不复制源码、不 vendor | 在第三方声明中注明；不复制即无需在仓库内附带其 LICENSE 全文 |
| Vue Vben Admin v5.7 | MIT | `Copyright (c) 2024-present, Vben` | 代码裁剪复制到 `web/` | 保留上游 `LICENSE` 原文；保留源码内既有版权注释；声明派生关系（§9.2） |
| Go 直接依赖（如 `github.com/golang-jwt/jwt/v5` MIT、`golang.org/x/crypto` BSD-3-Clause） | MIT / BSD-3-Clause | 各自上游 | `go.mod` 依赖 | 列入第三方声明 |
| npm 直接依赖（Element Plus、Vue、Vite、axios、pinia 等） | MIT 为主 | 各自上游 | `pnpm` 依赖，`pnpm-lock.yaml` 锁定 | 列入第三方声明；不再单独复制每个包的 LICENSE |
| Clavis 自身代码 | MIT | 见根 `LICENSE` | — | — |

### 9.2 仓库内的落盘要求

1. **根 `LICENSE`**：Clavis 自己的 MIT 全文，版权行 `Copyright (c) 2027 Clavis Authors`（实现阶段确定署名，例如 `Clavis Authors <https://github.com/chang110/clavis>`）
2. **`web/LICENSE`**：**原样保留** Vben 上游 MIT LICENSE 全文（含 `Copyright (c) 2024-present, Vben`），禁止覆盖、删除或改写
3. **`web/README.md`**：明确声明 `web/` 派生自 Vue Vben Admin v5.7.0（MIT，链接上游仓库与 LICENSE），列出裁剪与修改清单、保留上游许可证的位置，以及同步上游的步骤
4. **保留上游版权痕迹**：
   - 不删除源码中既有的版权/许可注释与 `@vben` 包名、作者信息
   - 保留 `internal/vite-config/src/plugins/license.ts`，构建产物继续注入 Vben 版权头
   - 保留上游随附的任何许可文件（基线 v5.7.0 tag 无字体资源；若升级后引入字体等 OFL 资源，须保留其 `OFL.txt`）
   - 修改 Vben 文件时只做必要改动，不抹除原始署名；新增的业务文件不冒用上游署名
5. **`THIRD_PARTY_NOTICES.md`**（仓库根）：
   - 列出 GoFrame、Vue Vben Admin 的许可证、版权行、上游链接、在本仓库中的使用方式（依赖 / 派生代码）
   - 列出前后端直接依赖及其许可证；npm 部分以 `pnpm licenses list` 输出为来源、Go 部分以 `go.mod` 直接依赖为准（实现阶段写入并随依赖变更更新）
   - 若未来引入 OFL 等特殊许可资源（如字体），说明其许可文本位置
6. **`README.md`** 末尾设「致谢」段：点名感谢 GoFrame、Vue Vben Admin、Element Plus 等开源项目并附链接与许可证；同时给出 Clavis 自身的许可证
7. **原创边界**：除 `web/` 中的 Vben 派生代码外，后端、业务前端代码、SQL、文档均为原创，不复制任何其他开源 admin 框架的源码、命名或文案（呼应 §1.1）
8. **CI 合规检查**：`server`/`web` 任务之外加一个轻量 `license-check` 步骤，校验根 `LICENSE`、`web/LICENSE`、`THIRD_PARTY_NOTICES.md`、`web/README.md` 均存在且非空，并校验 `web/LICENSE` 文本与上游一致

### 9.3 分发注意

- 打包 Docker 镜像或前端产物时，`web/LICENSE` 与上游版权头必须随产物保留（镜像内保留许可证目录或将声明随附）；若引入 OFL 等字体资源，其许可文本同样随产物保留
- 项目若未来引入非 MIT/Apache-2.0 类依赖（如 GPL/AGPL），需先评审再引入

## 10. 文档体系与同步规则

开源项目的文档是交付物的一部分，与代码同等级维护：**文档随代码同步提交，不允许事后补写**。

### 10.1 原则

1. **同提交原则**：功能、接口、配置项、表结构、权限码任一变更，对应文档必须在同一个提交 / PR 中更新
2. **代码即接口文档**：接口细节以 GoFrame 自动生成的 OpenAPI（`/api.json`、`/swagger`）为权威来源；`docs/` 只维护接口总览、约定与示例
3. **面向新人**：照 README 能在 5 分钟内本地跑起来；照 `docs/backend.md`、`docs/frontend.md` 能独立完成「新增一个模块 / 页面」
4. **中英双语 README**：`README.md` 为中文主文档，`README.en.md` 为英文简版；`docs/` 以中文为准

### 10.2 文档清单与更新时机

| 文档 | 内容 | 何时必须更新 |
|---|---|---|
| `README.md` / `README.en.md` | 简介、特性、技术栈、快速开始、目录结构、文档索引、贡献入口、致谢、许可证 | 启动方式、端口、环境要求、功能清单变化时 |
| `CONTRIBUTING.md` | 开发环境、分支与提交规范、测试要求、PR 流程、文档要求 | 协作流程或规范变化时 |
| `AGENTS.md` | AI 协作总则：必读文档路由、硬性约定、常用命令、检查清单（唯一权威，§12.2） | 约定、命令、目录、流程变化时 |
| `CLAUDE.md` / `.github/copilot-instructions.md` | 对 `AGENTS.md` 的精简引用（给 Claude Code / Copilot 自动读取） | 与 `AGENTS.md` 同步更新 |
| 关键文件头约定注释（§12.3 清单） | 文档、表结构、权限码、上游文件约定 | 文件职责/约定/相关文档变化时（与代码同提交） |
| `docs/architecture.md` | 模块划分、后端分层、中间件链、鉴权流程、请求生命周期 | 分层 / 中间件 / 鉴权逻辑变化时 |
| `docs/extension.md` | 扩展指南：新增 API / 新增模块 / 新增页面 / 新增权限码与菜单 / 新增配置项 / 新增错误码 / 新增中间件的完整步骤与 Checklist（§11） | 扩展点、注册处、命令、约定变化时 |
| `docs/backend.md` | 后端分层约定、`gf` 生成命令、model/service/dao 约定 | 目录约定、生成命令变化时 |
| `docs/frontend.md` | Vben 裁剪说明、目录约定、新增页面 / 菜单 / 权限码步骤、请求与错误提示约定 | 前端约定、目录、Vben 基线变化时 |
| `docs/configuration.md` | `config.yaml` 字段、环境变量、MySQL/SQLite、Redis、JWT、CORS | 配置项增删改时 |
| `docs/database.md` | 表结构、字段说明、Mermaid 关系图 | 表 / 字段变更时 |
| `docs/permissions.md` | RBAC 模型、内置角色、完整权限码清单 | 菜单 / 权限码 / 角色变化时 |
| `docs/development.md` | 本地环境（Go 1.25、Node、pnpm）、启动、测试、`gf` 生成命令、常见问题 | 命令 / 脚本 / 工具链变化时 |
| `docs/deployment.md` | docker compose、生产环境变量、Nginx 反代、升级与备份 | 部署方式变化时 |
| `docs/roadmap.md` | 里程碑与 MVP 后计划 | 里程碑调整时 |
| `CHANGELOG.md` | Keep a Changelog 格式；`Unreleased` 段随每次变更更新，发版时归档；起始版本 `0.1.0` | 每个 PR / 每次发版 |
| `web/README.md` | Vben 派生声明、裁剪与修改清单、上游同步方法、许可证位置（§9） | 裁剪 / 升级 Vben 时 |
| `THIRD_PARTY_NOTICES.md` | 第三方许可与版权声明（§9） | 依赖增删时 |

### 10.3 提交与 PR 规则

- **提交规范**：Conventional Commits，`<type>(<scope>): <说明>`；type 取 `feat|fix|docs|refactor|test|chore|ci`，scope 取 `server`、`web`、`docs`、`ci`、`deploy` 等
- **PR 模板**（`.github/PULL_REQUEST_TEMPLATE.md`）checklist 必含：
  - 相关测试已通过（写明命令）
  - **文档已同步更新**（列出更新的文档路径）
  - `CHANGELOG.md` 的 `Unreleased` 段已更新
  - 无第三方项目的名称/文案/复制代码（§1.1）
- 涉及接口 / 权限码 / 表结构的 PR，必须在同一 PR 更新 `docs/permissions.md`、`docs/database.md` 或接口总览
- Issue 模板：bug 报告（版本、复现步骤、期望/实际）与功能请求（场景、方案）

### 10.4 阶段文档 Gate（对应 §7）

每个阶段收尾必须满足，缺一不得进入下一阶段：

- 该阶段对应的文档清单（§7 表格第 3 列）全部更新并随代码一起提交
- `CHANGELOG.md` 的 `Unreleased` 段已记录本阶段变更
- 文档中的每条命令、示例均实际执行验证通过（不允许写入未验证的命令或输出）

### 10.5 文档校验（CI）

- `docs-check` 任务：运行 `scripts/check-docs.mjs`，校验以下内容的 Markdown 相对链接有效性、必需文档存在且非空：
  - `README.md`、`README.en.md`、`CONTRIBUTING.md`、`CHANGELOG.md`、`AGENTS.md`、`CLAUDE.md`、`.github/copilot-instructions.md`
  - `docs/*.md`
- 检查 `docs/permissions.md` 中的权限码与模块 seed（`server/internal/bootstrap/seed/*.go` 中的 `permission` 字面量）一致（同一脚本中的简单集合比对）
- 检查 §12.3 清单中的关键文件头部前 40 行含「约定」标记（§12.5）
- 运行 `make deploy-check`（`scripts/check-deploy.mjs`）：校验 `deploy/` 模板、`.dockerignore`、Makefile/CI 接入与安全契约；检测到 Docker 时执行 `docker compose -f deploy/docker-compose.yml --env-file deploy/.env.example config -q`
- 文档检查失败即阻断合并

## 11. 扩展规范（Extending Clavis）

Clavis 的扩展以「**约定位置 + 自动注册 + 单一事实来源**」为原则：新增能力时，代码放到约定目录、在唯一登记处登记，其余链路（路由、权限、菜单、API 记录）由框架自动贯通。

### 11.1 扩展点地图

| 我想做… | 新增/修改位置 | 需要登记/配置 | 必须同步的文档 |
|---|---|---|---|
| 已有模块新增一个接口 | `server/api/<module>/v1/*.go`、`internal/controller/<module>/`、`internal/logic/<module>/` | 路由由 `group.Bind` 自动注册（**不改 router.go**）；如需新权限码 → 改 `seed_<module>.go` | `docs/permissions.md`（若新增权限码）、`CHANGELOG.md` |
| 新增后端模块 | 见 §11.3 步骤 1–10 | `internal/cmd/router.go` 的 `group.Bind(...)` 加一行；`internal/bootstrap/seed/seed.go` 的 `All` 加一行 | `docs/database.md`、`docs/permissions.md`、`README.md` 功能清单、`CHANGELOG.md` |
| 新增数据表 | `server/manifest/sql/{mysql,sqlite}.sql`（两份都改） | `gf gen dao` 重新生成 `dao/entity/do` | `docs/database.md` |
| 新增前端页面 | `web/apps/web-ele/src/views/<module>/<page>/index.vue` | 后台「菜单管理」配置 `component: /<module>/<page>/index`，或在模块 seed 中声明菜单 | `docs/frontend.md`（仅当约定变化时） |
| 新增前端 API 调用 | `web/apps/web-ele/src/api/<module>/<entity>.ts` | — | — |
| 新增权限码 | 模块 seed 中 `cl_menu` 按钮节点的 `permission` | 角色管理里绑定给角色 | `docs/permissions.md`（CI 校验与 seed 一致） |
| 新增配置项 | `server/manifest/config/config.yaml` + 读取处（`internal/consts` 或 `set`） | 需要环境变量覆盖时补 `server/.env.example` | `docs/configuration.md` |
| 新增错误码 | `server/internal/consts/code.go` | — | `docs/architecture.md`（错误码表） |
| 新增中间件 | `server/internal/middleware/` | `internal/cmd/router.go` 挂到对应分组 | `docs/architecture.md`（中间件链） |
| 新增字典 | 模块 seed 中写 `cl_dict_type`/`cl_dict_data` | — | —（数据变更无需改文档） |
| 只加菜单/页面配置（不改代码） | 后台「系统管理 → 菜单管理」 | — | — |

### 11.2 新增一个 API 的流程（已有模块，不改路由）

示例：给用户模块加「批量禁用」`POST /api/v1/system/users/batch-disable`。

1. **定义接口**（`server/api/system/v1/user.go`）：新增 Req/Res，`g.Meta` 写相对路径、方法、分组、摘要（分组 `/api/v1` 在 router 中统一加，`path` 不写 `/api/v1` 前缀）
   ```go
   type UserBatchDisableReq struct {
       g.Meta `path:"/system/users/batch-disable" method:"post" tags:"系统管理" summary:"批量禁用用户"`
       Ids []int64 `json:"ids" v:"required#请选择用户"`
   }
   type UserBatchDisableRes struct{}
   ```
2. **生成/更新控制器**：`gcd server && gf gen ctrl`，在 `internal/controller/system/` 的实现方法里转发到 service
   ```go
   func (c *ControllerV1) UserBatchDisable(ctx context.Context, req *v1.UserBatchDisableReq) (res *v1.UserBatchDisableRes, err error) {
       return nil, service.User().BatchDisable(ctx, req.Ids)
   }
   ```
3. **业务实现**（`internal/logic/user/`）：在对应 logic 文件新增方法，`gf gen service` 更新 `internal/service` 接口
4. **权限码**：优先复用已有权限码（如 `system:user:update`）；确需新权限码时，在 `internal/bootstrap/seed/seed_system.go` 的「用户管理」按钮节点下增加节点与 `permission`
5. **API 记录**：无需手工处理——启动时 `app.syncApiOnStart` 自动补齐，或调 `POST /api/v1/system/apis/sync`
6. **授权**：后台「角色管理 → 分配 API / 菜单」给目标角色勾选
7. **测试**：在对应模块测试文件补正常与异常用例（权限、校验）
8. **文档**：新增权限码 → 更新 `docs/permissions.md`；新增错误码 → 更新 `docs/architecture.md`；`CHANGELOG.md` 的 `Unreleased` 段记录

### 11.3 新增一个后端模块的流程（以 `example` 模块为范本）

以新增 `article` 模块（表 `cl_xxx`）为例：

1. **建表 DDL**：同时修改 `server/manifest/sql/mysql.sql` 与 `server/manifest/sql/sqlite.sql`（`CREATE TABLE IF NOT EXISTS`，字段命名 `snake_case`，含 `created_at`、`updated_at`，需要软删除加 `deleted_at`）
2. **生成数据层**：`cd server && gf gen dao`（读 `hack/config.yaml` 的数据库连接）→ 产出 `internal/dao/cl_xxx.go`、`internal/model/entity/cl_xxx.go`、`internal/model/do/cl_xxx.go`
3. **接口定义**：`server/api/<module>/v1/<entity>.go`（一个资源一个文件，Req/Res 按 §4.5 风格）
4. **控制器**：`gf gen ctrl` 生成骨架后，在 `internal/controller/<module>/` 实现方法；模块对外暴露 `NewV1()`
5. **业务逻辑**：`internal/logic/<module>/<entity>.go`，实现 `Service`；运行 `gf gen service` 生成/更新 `internal/service` 接口
6. **路由登记（唯一手工登记点）**：`internal/cmd/router.go` 的 `group.Bind(...)` 列表中加入 `xxx.NewV1()`
7. **模块种子**：新建 `internal/bootstrap/seed/seed_<module>.go`，导出 `Seed<Module>(ctx)`（如 `SeedSystem`），写入菜单树（目录/菜单/按钮 + `permission`）、词典等；在 `internal/bootstrap/seed/seed.go` 的 `All` 有序清单（`[]seed.Module{{Name, Seed}}`）中登记
8. **测试**：`internal/logic/<module>/*_test.go` + 集成测试用例（权限与 CRUD）
9. **前端**（如需界面）：`views/<module>/<entity>/index.vue` + `api/<module>/<entity>.ts`；菜单由 seed 或后台菜单管理提供，`component` 填 `/<module>/<entity>/index`
10. **文档**：`docs/database.md`、`docs/permissions.md`、`README.md` 功能清单、`CHANGELOG.md`；扩展流程本身有变化时更新 `docs/extension.md`

**`internal/cmd/router.go` 结构（全站唯一的路由/中间件注册处）**：

```go
func registerRoutes(s *ghttp.Server, cfg *config.Config, tokens *jwt.Manager) {
    // 全局中间件：覆盖未匹配路由、方法不允许与 panic，保证统一 JSON 响应与 CORS/Request-Id。
    s.Use(
        middleware.CORS(cfg.CORS.AllowOrigins),
        middleware.RequestLog(),
        middleware.Response(),
    )
    s.Group("/api/v1", func(group *ghttp.RouterGroup) {
        group.Middleware(
            middleware.Auth(tokens),
            middleware.Permission(),
        )
        group.Bind(
            auth.NewV1(),    // /auth/codes、/user/info、/menu/all（公开路径由 Auth 白名单放行）
            system.NewV1(),  // /system/**
            example.NewV1(), // /example/**
            // 新增模块：在此加一行
        )
    })
}
```

- 免登录白名单（`POST /auth/login`、`POST /auth/refresh`、`POST /auth/logout`，按 HTTP 方法 + 完整路由模板匹配）维护在 `internal/middleware/auth.go`
- 权限中间件按**路由模板**匹配（模板取自处理器注册路由 `r.GetServeHandler().Handler.Router.Uri`，如 `/api/v1/system/users/{id}`），与 `cl_api.path` 中存储的模板一致

### 11.4 新增前端页面的流程

1. 页面文件：`web/apps/web-ele/src/views/<module>/<page>/index.vue`
2. API 文件：`web/apps/web-ele/src/api/<module>/<page>.ts`（类型用 `namespace` 声明）
3. 菜单：二选一——后台「系统管理 → 菜单管理」新增（类型 `menu`，`component` = `/<module>/<page>/index`，`name` 全局唯一），或在模块 seed 中声明（新环境初始化需要）
4. 按钮权限：页面内 `v-access:code="'<module>:<page>:create'"`；权限码必须已在菜单/按钮节点中定义
5. **无需改前端路由**：`router/access.ts` 通过 `import.meta.glob('../views/**/*.vue')` 自动收录页面，路由由后端 `/menu/all` 下发
6. 菜单 path 与 component 约定：一级目录 `path: /<module>`，页面 `path: <page>`，`component: /<module>/<page>/index`

### 11.5 扩展自检清单（扩展类 PR 必须逐项确认）

- [ ] 接口/模块四件套齐全：`api`、`controller`、`logic`、`service`（数据表另有 `dao`/`entity`/`do`）
- [ ] 新模块已在 `internal/cmd/router.go` 的 `group.Bind(...)` 登记；新 API 无需改 router（`Bind` 自动注册）
- [ ] 菜单/按钮权限已在 `seed_<module>.go` 定义；新 seed 文件已在 `seed.go` 的 `All` 登记
- [ ] `cl_api` 可通过启动同步 / `POST /api/v1/system/apis/sync` 自动补齐（不手工维护 API 种子）
- [ ] DDL 两份（mysql + sqlite）同步修改且可重复执行
- [ ] `docs/permissions.md` 与 seed 中的权限码一致（CI `docs-check`）
- [ ] 新增逻辑有测试；冒烟脚本仍全绿
- [ ] 新增/修改的关键文件已写/更新文件头「约定」注释（§12.3、§12.5）
- [ ] `CHANGELOG.md` 的 `Unreleased` 段已更新

### 11.6 单一事实来源（Single Source of Truth）

| 信息 | 唯一来源 | 派生/自动同步 |
|---|---|---|
| 路由与中间件 | `internal/cmd/router.go` | API 记录由路由表自动同步到 `cl_api` |
| 菜单与权限码初始值 | `internal/bootstrap/seed/seed_<module>.go` | `db:init` 写入数据库；`/auth/codes` 按角色实时计算 |
| 表结构 | `manifest/sql/{mysql,sqlite}.sql` | `gf gen dao` 生成 `dao/entity/do` |
| 权限码文档 | `docs/permissions.md` | CI 校验与 seed 一致 |
| 配置项 | `manifest/config/config.yaml` | 文档 `docs/configuration.md` 与 `server/.env.example` |
| 接口文档 | 代码中的 `g.Meta` 注解 | GoFrame 自动生成 `/api.json`、`/swagger` |

### 11.7 为什么这样设计

- `group.Bind` 依 `g.Meta` 自动注册路由：新增接口不改路由表，避免"写了接口忘记注册"
- 启动时 API 同步：路由表是唯一事实来源，`cl_api` 不会随代码演进而漂移
- 种子用 Go 而非 SQL：跨 MySQL/SQLite 一致、可哈希密码、可幂等判断；按模块拆文件避免改核心脚本
- 前端 `import.meta.glob` 自动收集页面 + 后端下发菜单：加页面只放文件 + 配菜单，无需改路由代码

## 12. 文件头约定注释与 AI 协作规范

### 12.1 目的与三层落点

让后来的开发者（尤其是 AI 编码助手）在**不读完整文档**的情况下，读到相关文件就能知道：这个文件是做什么的、改动这里要守哪些约定、约定原文在哪、什么不能动。

信息分布在三层，任一层都能把读者引向正确的流程：

1. **入口层**：`AGENTS.md`（权威）+ `.github/copilot-instructions.md`（Copilot 自动读取）+ `CLAUDE.md`（Claude Code 自动读取）
2. **流程层**：`docs/extension.md` 等文档（详细步骤与清单）
3. **就近层**：关键文件头部的「约定」注释块（离代码最近，改代码时一定看得到）

### 12.2 AI 协作入口文件

| 文件 | 面向 | 内容 |
|---|---|---|
| `AGENTS.md` | 通用 AI 编码助手（Codex、Copilot CLI 等） | 项目速览、按任务路由的必读文档表、硬性约定（不得违反）、常用命令、提交前检查清单 |
| `.github/copilot-instructions.md` | GitHub Copilot | 精简版：重申硬性约定 + 指向 `AGENTS.md` / `docs/extension.md` |
| `CLAUDE.md` | Claude Code | 指向 `AGENTS.md` 与 `docs/extension.md` |

规则：
- `AGENTS.md` 是唯一权威；另外两个只做精简引用，**冲突时以 `AGENTS.md` 为准**；三者随约定变化同步更新（§10.2）
- `AGENTS.md` 必须包含以下章节（模板）：
  ```markdown
  # Clavis — AI 协作说明
  ## 项目速览（技术栈、目录地图、关键事实：后端 :8000 / 前端 :5777 / 接口前缀 /api/v1）
  ## 动手前必读（看任务 → 读哪份文档）
  | 任务 | 先读 |
  |---|---|
  | 新增 API / 模块 / 页面 / 权限码 / 配置 / 错误码 | docs/extension.md（照清单做） |
  | 改表结构 | docs/database.md + 两份 DDL + gf gen dao |
  | 改配置 | docs/configuration.md |
  | 改前端页面/菜单 | docs/frontend.md |
  | 提 PR / 提交 | CONTRIBUTING.md |
  ## 硬性约定（不得违反）
  1. 原创，无第三方 admin 框架痕迹；命名体系 cl_ / module:resource:action / clavis_refresh_token
  2. 文档随代码同提交；CHANGELOG.md 的 Unreleased 段同步更新
  3. 上游 Vben 文件最小改动：保留 LICENSE 与版权注释；packages/、internal/ 非必要不改
  4. 路由与中间件只在 internal/cmd/router.go 注册；菜单与权限码只写在 seed_<module>.go 或走后台菜单管理
  5. dao/entity/do/service 与 gf gen ctrl 骨架不手改，用 gf gen 重新生成
  6. 权限码格式 scope:resource:action；新增后同步 docs/permissions.md（CI 校验）
  7. SQL 走 GoFrame ORM；DDL 两份方言同步、幂等；种子用 Go 实现且幂等
  8. 新增/修改关键文件时同步文件头约定注释（见 §12.3）
  ## 常用命令（与 Makefile / package.json 一致，实测可用）
  ## 提交前检查清单（go test ./... / pnpm check:type / pnpm build:ele / node scripts/check-docs.mjs / 文档 / CHANGELOG）
  ```

### 12.3 文件头约定注释规范

**必须写文件头的文件与要点**：

| 文件 | 文件头必须写明的约定要点 |
|---|---|
| `server/internal/cmd/router.go` | 全站唯一路由/中间件注册处；新增模块在此 `group.Bind` 追加一行；已有模块加接口无需改这里；白名单在 `middleware/auth.go`；改 `/api/v1` 前缀的连带影响（cl_api、前端 env、Cookie Path） |
| `server/internal/cmd/cmd.go` | 子命令清单；改动同步 `docs/development.md` |
| `server/internal/bootstrap/seed/seed.go` | `All` 有序清单的登记规则；seed 必须幂等；新增模块在此登记 |
| `server/internal/bootstrap/seed/seed_<module>.go` | 本模块菜单/按钮权限/字典的初始值；唯一键判重、禁依赖固定自增 ID（用 name/code 查父节点）；component 必须对应 `web/apps/web-ele/src/views` 下页面；按钮节点必须带 `permission` |
| `server/api/<module>/v1/*.go` | `g.Meta` 的 path 不写 `/api/v1` 前缀；入参必须带 `v:` 校验；返回结构对齐统一响应；权限码与菜单节点对应关系 |
| `server/internal/controller/<module>/*.go` | 只做参数转发，不写业务；业务在 `internal/logic/<module>`；骨架由 `gf gen ctrl` 维护 |
| `server/internal/logic/<module>/*.go` | 业务实现所在；新增/修改方法后执行 `gf gen service` 更新接口；返回错误用 `consts/code.go` 中的错误码 |
| `server/internal/middleware/*.go` | 用途、挂载位置（router.go 的全局 `s.Use` 或 `/api/v1` 分组）；免登录白名单维护规则 |
| `server/internal/consts/code.go` | 错误码分段规则与 HTTP 状态映射；新增错误码同步 `docs/architecture.md` |
| `server/manifest/config/config.yaml` | 每个配置项行内注释；改后同步 `docs/configuration.md` 与 `server/.env.example` |
| `server/manifest/sql/{mysql,sqlite}.sql` | 只放 DDL；两份必须同步修改；语句幂等；种子在 `internal/bootstrap/seed`（不要在此写 INSERT 种子） |
| `server/hack/config.yaml` | 仅开发期 `gf gen` 配置；连接信息示例，不写真实密钥 |
| `server/internal/dao`、`model/entity`、`model/do`、`service/*.go` | 生成文件：由生成器维护，说明「改表/改 logic 后重新生成，不手改」（`dao` 外层包装文件可能不含 `DO NOT EDIT` 头） |
| `web/apps/web-ele/src/preferences.ts` | `accessMode: 'backend'`、`enableRefreshToken: true`、`defaultHomePath` 不得回退；覆盖项必须注明用途 |
| `web/apps/web-ele/src/router/access.ts` | 后端菜单驱动；禁止在此写死业务路由；新增页面只需放 views 并配菜单 |
| `web/apps/web-ele/src/api/request.ts` | 响应体 `{code, message, data}`、成功码 0、401 触发刷新、错误提示取 `message` 的约定；改动会同时影响后端与拦截器 |
| `web/apps/web-ele/src/api/core/*.ts` | 与后端 `/api/v1` 认证接口的一一对应关系（login/refresh/logout/codes、user/info、menu/all）；`refreshTokenApi` 返回纯字符串 |
| `web/apps/web-ele/src/views/<module>/<page>/index.vue` | 页面模板头：`component` 路径约定（`/<module>/<page>/index`）、对应 API 文件、按钮权限码用法 `v-access:code` |
| `web/apps/web-ele/.env.*` | `VITE_GLOB_API_URL=/api/v1` 与代理约定；改动同步 `docs/configuration.md` |
| `scripts/check-docs.mjs`、`.github/workflows/ci.yml` | 检查项清单；改规则同步 `docs/development.md` 与 PR 模板 |

**Go 文件头模板**（包文档注释下方紧跟约定块）：

```go
// Package cmd 提供进程入口与 HTTP 服务装配。
//
// 约定（详见 docs/extension.md）：
//   - 本文件是全站唯一的路由与中间件注册处。
//   - 新增模块：在 group.Bind(...) 中追加 xxx.NewV1()；已有模块加接口不须改这里。
//   - 免登录白名单维护在 internal/middleware/auth.go。
//   - 修改路由前缀 /api/v1 需同步：cl_api 数据、前端 VITE_GLOB_API_URL、refresh Cookie Path。
package cmd
```

**前端文件头模板**（TS / Vue）：

```ts
/**
 * 动态路由生成（后端菜单驱动）。
 *
 * 约定（详见 docs/extension.md）：
 * - accessMode 必须为 'backend'（src/preferences.ts）。
 * - 新增页面：放到 src/views/<module>/<page>/index.vue，并在菜单管理配置
 *   component: '/<module>/<page>/index'；禁止在本文件写死业务路由。
 */
```

**注释内容四要素**（按文件裁剪，不可缺「职责」与「相关文档」）：

1. 职责：本文件做什么
2. 该改哪里 / 怎么改（正向指引）
3. 禁止事项（`不要…` / `DO NOT`）
4. 相关文档相对路径：`docs/extension.md`、`docs/architecture.md` 等

写法要求：中文、短句、与实现一致；**注释与实现不符视为 bug，需与代码同提交修正**。

### 12.4 生成文件与上游文件的区别对待

- GoFrame 生成文件（`dao`、`entity`、`do`、`service`、`gf gen ctrl` 骨架）：保留工具生成头，并额外加一行中文说明「由 `gf gen ...` 生成，不要手改；改动来源：表结构 / logic / api」
- Vben 上游文件：**只做必要改动**，保留原有版权注释与 `@vben` 署名；新增的业务文件用项目自己的注释，不冒用上游署名

### 12.5 CI 校验（`scripts/check-docs.mjs` 扩展）

- 必需文件存在且非空：`AGENTS.md`、`CLAUDE.md`、`.github/copilot-instructions.md`、`docs/extension.md`
- §12.3 清单中的关键文件，头部前 40 行必须出现「约定」字样（或 `CONVENTION` 标记）
- `AGENTS.md` 不得与 `docs/extension.md` 的硬性约定互相矛盾（人工评审项，写入 PR checklist）
- 校验失败阻断合并
