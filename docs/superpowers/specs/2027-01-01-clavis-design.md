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
6. 文档：快速开始、架构说明、配置说明、贡献指南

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
│   │   ├── cmd/                             # 主命令（HTTP 服务） + db:init 子命令
│   │   ├── consts/                          # 常量、错误码
│   │   ├── controller/
│   │   │   ├── auth/
│   │   │   ├── system/
│   │   │   └── example/
│   │   ├── dao/                             # gf gen dao 生成
│   │   ├── logic/                           # 业务实现
│   │   ├── middleware/                      # Response / Auth / Permission / CORS
│   │   ├── model/
│   │   │   ├── do/                          # gf gen dao 生成
│   │   │   ├── entity/                      # gf gen dao 生成
│   │   │   └── *.go                         # 业务模型与出参模型
│   │   ├── service/                         # 服务接口（gf gen service 生成）
│   │   └── pkg/                             # jwt、password、menu 树构建、分页等工具
│   ├── manifest/
│   │   ├── config/config.yaml
│   │   └── sql/{mysql,sqlite}.sql           # 建表 + 种子数据（幂等）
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
│   ├── docker-compose.yml                   # mysql + redis(可选) + server
│   ├── Dockerfile.server
│   └── nginx.conf                           # 生产前端反代示例
├── docs/
│   ├── superpowers/specs/2027-01-01-clavis-design.md
│   ├── architecture.md
│   └── configuration.md
├── .github/workflows/ci.yml
├── LICENSE
├── THIRD_PARTY_NOTICES.md                   # 第三方组件许可与版权声明
├── Makefile                                 # 根级便捷命令
└── README.md
```

### 3.1 Vben 裁剪清单

基线：Vben Admin v5.7.0（代码取 `v5.7.0` tag，不取 main 分支；保留上游目录 `packages/`、`internal/` 结构，便于后续同步上游）。

- 保留：`apps/web-ele`、`packages/`、`internal/`、根配置（`pnpm-workspace.yaml`、`turbo.json`、`package.json`、lint/style 配置）
- **必须保留**：`web/LICENSE`（Vben 上游 MIT 原文）、`packages/@core/base/design/src/fonts/OFL.txt`（字体 SIL OFL 1.1 许可文本）、`internal/vite-config/src/plugins/license.ts`（构建时注入上游版权头）——详见 §9
- 删除：`apps/web-antd`、`apps/web-antdv-next`、`apps/web-naive`、`apps/web-tdesign`、`apps/backend-mock`、`playground`、`docs`、`apps/web-ele/src/views/demos`、`apps/web-ele/src/views/dashboard`（改用自有首页页面）
- 同步修改：从 `pnpm-workspace.yaml` 的 `packages` 列表移除 `docs`、`playground`；裁剪后重新生成并提交 `web/pnpm-lock.yaml`
- `web/README.md` 记录：上游基线版本与来源链接、许可证与版权声明、裁剪与修改清单、后续同步上游的方法
- 前端工程要求（沿用 Vben 5.7 声明）：Node `^22.18.0 || ^24.12.0`，pnpm `11.16.0`（`packageManager` 字段，用 `corepack enable` 即可满足；当前机器 pnpm 9 需升级）

## 4. 后端设计

### 4.1 启动与配置

- 入口：`main.go` → `internal/cmd`（`gcmd`），两个子命令：
  - 默认 `main`：启动 HTTP 服务
  - `db:init`：按当前数据库驱动的配置，执行 `manifest/sql/<driver>.sql` 建表并写入种子数据；可重复执行（`CREATE TABLE IF NOT EXISTS` + 种子按唯一键存在性跳过）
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
  secret: "change-me-in-production"
  accessExpire: 30m
  refreshExpire: 168h
  cookieName: "clavis_refresh_token"
  cookieSecure: false
redis:            # 可选；未配置 value 时使用本地 gcache
  address: ""
cors:
  allowOrigins: "*"
```

- 本地开箱用 SQLite：`database.default.link: "sqlite::@file(./clavis.db)"`，驱动包 `github.com/gogf/gf/contrib/drivers/sqlite/v2`
- 生产用 MySQL 8：驱动包 `github.com/gogf/gf/contrib/drivers/mysql/v2`
- 数据库访问全部通过 GoFrame ORM（`g.DB()`/`dao`），不写方言 SQL（两份 `manifest/sql` 仅用于初始化）
- 环境变量覆盖配置使用 GoFrame 默认机制（`GF_` 前缀，例如 `GF_DATABASE_DEFAULT_LINK`），并在 `.env.example` 与 README 中说明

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

- `Response` 中间件统一包装 handler 的返回值与错误，按错误码映射 HTTP 状态码（Vben 的 token 刷新依赖 HTTP 401）
- 校验错误由 GoFrame `v:` 标签产生，中间件统一转换为 `40000` + 中文 message
- 未捕获 panic 由 GoFrame recover 中间件兜底，返回 `50000`
- **例外**：`POST /auth/refresh` 不经过响应包装，直接返回新的 accessToken 字符串（Vben `baseRequestClient` 的 `resp.data` 用法约定）

### 4.3 认证（JWT 双 token）

- 登录 `POST /api/v1/auth/login`：校验 username + 密码（bcrypt），成功返回 `{accessToken}` 并下发 HttpOnly Cookie `clavis_refresh_token`（Path=`/api/v1/auth`，SameSite=Lax，`HttpOnly`，`Secure` 由配置控制，有效期 7 天）
- access token：HS256，30 分钟，载荷 `{uid, username, roles[], jti, exp, iat}`，请求头 `Authorization: Bearer <token>`
- `POST /api/v1/auth/refresh`：从 Cookie 读取 refresh token 校验 → 轮换（旧 refresh 加入黑名单）→ 返回新 access token 字符串；失败返回 HTTP 401
- `POST /api/v1/auth/logout`：当前 refresh token 与 access token 加入黑名单，清 Cookie
- 黑名单（jti 集合）默认存本地 `gcache`；配置了 `redis.address` 时自动改用 Redis，重启不丢
- 密码策略：bcrypt(cost=10)，最短 6 位；种子管理员 `admin / 123456`（README 提示首次登录后修改）
- 令牌失效（401）时前端自动刷新并重放请求，刷新失败则登出（Vben 内置流程）

### 4.4 授权（RBAC）

- 模型：`用户 --(多对多)--> 角色 --(多对多)--> 菜单(含按钮) / API`
- 内置角色 `super_admin`：绕过所有权限判定，不可删除、不可修改 code、不可移除内置管理员账号的绑定
- 权限中间件：按 `(HTTP method, 路由 path)` 匹配 `cl_api` 记录；取当前用户所有角色绑定的 API 集合，命中放行；未绑定任何 API 的路径仅要求已登录；命中失败返回 `40300`
- 公开接口（无需登录）：`/auth/login`、`/auth/refresh`、`/api.json`、`/swagger`；其余 `/api/v1/**` 均需登录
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
| POST | `/auth/logout` | 登出，清 Cookie、拉黑令牌 |
| GET | `/auth/codes` | 当前用户权限码 `string[]` |
| GET | `/user/info` | `{userId, username, realName, avatar, roles, desc, homePath}` |
| GET | `/menu/all` | 当前用户菜单树（Vben 后端路由结构） |
| GET | `/system/stats` | 首页统计 `{userCount, roleCount, menuCount, apiCount, articleCount}`（登录即可访问） |

系统管理（RESTful）：

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/system/users` | 分页列表（`page, pageSize, keyword, status, roleId`） |
| GET | `/system/users/{id}` | 详情（含 roleIds） |
| POST | `/system/users` | 新增（username/password/nickname/email/phone/status/remark/roleIds） |
| PUT | `/system/users/{id}` | 更新（不含密码；可更新 roleIds） |
| DELETE | `/system/users/{id}` | 删除（软删除；不可删除自己与内置管理员） |
| PUT | `/system/users/{id}/password` | 重置密码 `{password}` |
| PUT | `/system/users/{id}/status` | 启用/禁用 `{status}` |
| GET | `/system/roles` | 分页列表（`page, pageSize, keyword, status`） |
| GET | `/system/roles/{id}` | 详情 |
| POST | `/system/roles` | 新增 |
| PUT | `/system/roles/{id}` | 更新 |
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
| POST | `/system/apis/sync` | 从已注册路由同步缺失的 API 记录 |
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
- `meta.title` 直接返回中文标题（Vben i18n 未命中时原样显示）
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

MySQL 与 SQLite 各维护一份初始化脚本 `manifest/sql/mysql.sql`、`manifest/sql/sqlite.sql`（含建表与种子，幂等）。

### 4.8 种子数据

- 用户：`admin / 123456`（昵称「超级管理员」，绑定 `super_admin`）
- 角色：`super_admin`（超级管理员，内置）、`admin`（管理员）、`user`（普通用户）
- 菜单树：
  - 首页：目录 `Dashboard`（`/dashboard`，redirect `/dashboard/index`）→ 概览 `DashboardHome`（path `index`，component `/dashboard/index`，affix，页面文件 `views/dashboard/index.vue`）
  - 系统管理 `/system` → 用户管理 `/system/user/index`、角色管理 `/system/role/index`、菜单管理 `/system/menu/index`、接口管理 `/system/api/index`、字典管理 `/system/dict/index`（每个页面下挂对应按钮权限节点，含 permission）
  - 示例管理 `/example` → 文章管理 `/example/article/index`
- API：与 §4.5 注册路由对齐的全量 `cl_api` 记录（由 `db:init` 种子提供，也可用 `sync` 补齐）
- 字典：`article_category`（技术/产品/随笔）、`common_status`（启用/禁用）
- 示例文章：3 条数据

### 4.9 日志与可观测性

- 请求日志中间件：method、path、状态码、耗时、请求 ID（写入 glog，结构化）
- 业务错误记录 warn，内部错误记录 error 与堆栈
- `/api.json` 与 `/swagger` 暴露 GoFrame 自动生成的 OpenAPI 文档（受配置开关控制，生产可关闭）

## 5. 前端设计（`web/apps/web-ele`）

### 5.1 配置改动

- `src/preferences.ts` 覆盖：`app.accessMode: 'backend'`、`app.enableRefreshToken: true`、`app.name: 'Clavis'`、`app.defaultHomePath: '/dashboard/index'`
- `.env.development`：`VITE_GLOB_API_URL=/api/v1`、`VITE_NITRO_MOCK=false`
- `.env.production`：`VITE_GLOB_API_URL=/api/v1`
- Vite dev 代理：`/api` → `http://127.0.0.1:8000`（保留路径前缀，后端路由即 `/api/v1/...`）
- 删除 `src/views/demos` 与相关路由/菜单引用

### 5.2 API 层

- `src/api/core/*` 保持 Vben 约定（`/auth/login`、`/auth/refresh`、`/auth/logout`、`/auth/codes`、`/user/info`、`/menu/all`），仅调整 `refreshTokenApi` 的类型为返回字符串（匹配后端纯字符串返回）
- 新增：
  - `src/api/system/user.ts`、`role.ts`、`menu.ts`、`api.ts`、`dict.ts`
  - `src/api/example/article.ts`
  - 类型定义放各文件内 `namespace`，与后端字段一一对应

### 5.3 页面

| 页面 | 路径 | 功能 |
|---|---|---|
| 登录 | `/auth/login`（Vben 内置） | 账号密码登录；隐藏二维码/注册/手机登录入口 |
| 首页 | `/dashboard/index` | 概览页：统计卡片（用户数/角色数/菜单数/API 数/文章数，数据来自 `GET /system/stats`）+ 欢迎信息 |
| 用户管理 | `/system/user` | 搜索（关键字/状态）、表格分页、新增/编辑抽屉、重置密码、启用禁用、分配角色（表单内多选）、删除 |
| 角色管理 | `/system/role` | 列表 + 新增/编辑、分配菜单权限（树形勾选）、分配 API 权限（表格多选）、删除 |
| 菜单管理 | `/system/menu` | 树形表格、新增/编辑（目录/菜单/按钮类型切换，字段联动显隐）、删除 |
| 接口管理 | `/system/api` | 列表 + 搜索、新增/编辑、删除、一键同步 |
| 字典管理 | `/system/dict` | 左侧字典类型 + 右侧字典数据联动，增删改 |
| 文章管理 | `/example/article` | 列表 + 搜索、新增/编辑、删除 |

- 所有页面使用 Element Plus + Vben 表格/表单习惯；按钮使用 `v-access:code` 控制
- 请求失败提示直接使用后端 `message`
- 用户信息菜单区展示昵称/头像，支持退出登录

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
- job `web`：setup-node 24 + pnpm 11.16.0 → `pnpm install --frozen-lockfile` → `pnpm check:type`（= `turbo run typecheck`）→ `pnpm build:ele`（= `pnpm run build --filter=@vben/web-ele`）（工作目录 `web`）
- job `license-check`：校验根 `LICENSE`、`web/LICENSE`（与上游 Vben 原文一致）、`THIRD_PARTY_NOTICES.md`、`web/README.md`、字体 `OFL.txt` 存在且非空（§9.2）

### 6.4 端到端验收（手动 + 冒烟脚本）

1. `cd server && go run main.go db:init`（SQLite 默认配置）或 MySQL 后执行
2. `go run main.go` 启动 8000 端口
3. `cd web && pnpm install && pnpm dev` 启动 5777 端口
4. 浏览器登录 `admin / 123456` → 进入首页 → 各菜单可访问
5. 新建角色（仅绑定用户列表 API）→ 新建用户绑定该角色 → 登录该用户：菜单只显示用户管理、无新增按钮、直接请求新增接口返回 403
6. `curl` 冒烟脚本（`server/hack/smoke.sh`）：登录 → 取 codes → 列表 → 建文章 → 删文章，全部成功

## 7. 实现顺序

| 阶段 | 内容 | 完成标准 |
|---|---|---|
| 1 | 仓库骨架：LICENSE、THIRD_PARTY_NOTICES.md、README、Makefile、CI、deploy 模板 | 目录齐全，CI 可跑，合规检查通过 |
| 2 | server 底座：配置、cmd、中间件、错误码、JWT、dao/entity、`db:init`、SQL 种子（mysql+sqlite） | `go run main.go db:init` 成功且幂等，服务启动 |
| 3 | server 业务：auth/user/role/menu/api/dict/example | 冒烟脚本全绿 |
| 4 | web 集成：Vben 裁剪、配置改动、API 层、页面、菜单对齐 | 登录进入后台，各页面可 CRUD |
| 5 | 测试补齐 + 端到端验收 | `go test ./...` 全绿，`pnpm check:type && pnpm build:ele` 通过，人工验收 §6.4 |
| 6 | 文档：README（快速开始）、architecture.md、configuration.md | 新人照 README 可跑起项目 |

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
| 版权合规 | 保留上游 LICENSE 与版权声明、维护 `THIRD_PARTY_NOTICES.md`、CI 校验 | 遵循 MIT 与 OFL 的声明保留义务（§9） |

## 9. 许可证与版权合规

本项目基于两个 MIT 协议的开源框架构建：**GoFrame** 与 **Vue Vben Admin**。MIT 协议要求在软件及重要部分的副本中保留版权声明与许可声明，因此按下列规则执行。

### 9.1 许可矩阵

| 组件 | 许可证 | 版权声明（原文） | 引入方式 | 合规要求 |
|---|---|---|---|---|
| GoFrame v2 | MIT | `Copyright (c) 2017 GoFrame Team https://goframe.org` | `go.mod` 依赖，不复制源码、不 vendor | 在第三方声明中注明；不复制即无需在仓库内附带其 LICENSE 全文 |
| Vue Vben Admin v5.7 | MIT | `Copyright (c) 2024-present, Vben` | 代码裁剪复制到 `web/` | 保留上游 `LICENSE` 原文；保留源码内既有版权注释；声明派生关系（§9.2） |
| Vben 内置字体（Noto） | SIL OFL 1.1 | `Copyright 2022 The Noto Project Authors` | 随 `web/` 复制 | 保留 `packages/@core/base/design/src/fonts/OFL.txt` 原文 |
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
   - 保留字体目录下的 `OFL.txt` 及上游随附的任何许可文件
   - 修改 Vben 文件时只做必要改动，不抹除原始署名；新增的业务文件不冒用上游署名
5. **`THIRD_PARTY_NOTICES.md`**（仓库根）：
   - 列出 GoFrame、Vue Vben Admin 的许可证、版权行、上游链接、在本仓库中的使用方式（依赖 / 派生代码）
   - 列出前后端直接依赖及其许可证；npm 部分以 `pnpm licenses list` 输出为来源、Go 部分以 `go.mod` 直接依赖为准（实现阶段写入并随依赖变更更新）
   - 说明字体 OFL 许可文本位置
6. **`README.md`** 末尾设「致谢」段：点名感谢 GoFrame、Vue Vben Admin、Element Plus 等开源项目并附链接与许可证；同时给出 Clavis 自身的许可证
7. **原创边界**：除 `web/` 中的 Vben 派生代码外，后端、业务前端代码、SQL、文档均为原创，不复制任何其他开源 admin 框架的源码、命名或文案（呼应 §1.1）
8. **CI 合规检查**：`server`/`web` 任务之外加一个轻量 `license-check` 步骤，校验根 `LICENSE`、`web/LICENSE`、`THIRD_PARTY_NOTICES.md`、`web/README.md`、`packages/@core/base/design/src/fonts/OFL.txt` 均存在且非空，并校验 `web/LICENSE` 文本与上游一致

### 9.3 分发注意

- 打包 Docker 镜像或前端产物时，`web/LICENSE`、上游版权头、OFL 字体许可文本必须随产物保留（镜像内保留许可证目录或将声明随附）
- 项目若未来引入非 MIT/Apache-2.0 类依赖（如 GPL/AGPL），需先评审再引入
