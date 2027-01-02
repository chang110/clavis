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
| 种子 | `server/internal/bootstrap/seed` | 模块化 Go 种子（`system`、`example`），`db:init` 执行，幂等 |

## 启动与初始化流程

- 启动：`main.go` 注册 mysql/sqlite 驱动 → `cmd.Main` → `config.Load` → `jwt.NewBlacklist` / `jwt.New` → `g.Server()` → `registerRoutes` → `s.Run()`；`registerRoutes` 挂载的 `apiSyncPlugin` 在 GoFrame 完成 preBind 路由绑定后、开始监听前执行启动同步（`app.syncApiOnStart` 为 true 时扫描路由补齐 `cl_api` 并确保默认角色 API 绑定，未发现业务路由或同步失败返回错误并阻止启动）。
- `db:init`：由 `database.default.link` 前缀确定 mysql/sqlite → 执行嵌入的 DDL 全部语句 → `seed.Run` 按 `seed.All` 顺序执行（`system` 系统角色/菜单/字典/管理员 → `example` 示例文章，幂等）。

## 中间件链（顺序）

CORS → RequestLog → Response 通过 `s.Use` 全局挂载，覆盖所有请求（包括未匹配路由、方法不允许与 panic）；Auth → Permission 只挂在 `/api/v1` 路由分组上，仅参与已匹配路由。

1. `middleware.CORS(allowOrigins)`：跨域（配置项 `cors.allowOrigins`，逗号分隔；显式列出的来源回显 Origin、设置 `Vary: Origin` 并允许 credentials；`*` 仅设置 `Access-Control-Allow-Origin: *` 且不发送 credentials；OPTIONS 预检直接返回 204）
2. `middleware.RequestLog()`：透传/生成 `X-Request-Id`，记录 method/path/最终状态码/耗时；位于 `Response` 外层以记录最终状态码
3. `middleware.Response()`：统一响应 `{code, message, data}` 与错误码 → HTTP 状态映射；错误响应 `data` 恒为 `null`；错误与框架层/handler 写入的非 200 状态优先于已写缓冲（panic recover 文本与自写 5xx 文本会被丢弃并脱敏）；框架错误统一归一化（ValidationFailed/InvalidParameter→40000、CodeNotFound→40400、CodeInternalError/数据库/未知框架码→50000；Clavis 4xxxx 与业务 1xxxx 保留）；5xx 对外仅返回通用文案，完整错误写日志；未匹配路由（含方法不允许）的框架 404 经 `normalizeStatus` 输出统一 JSON；仅当 handler 已自行写出 200 响应（如 `/api/v1/auth/refresh` 纯字符串、`/api.json`、`/swagger`）时跳过包装
4. `middleware.Auth(tokens)`：解析 `Authorization: Bearer`，校验签名/过期/类型/黑名单后实时查询 `cl_user`（未软删且 `status=1`）并从 `cl_user_role` JOIN `cl_role(status=1)` 加载启用角色写入 ctx；禁用/软删用户返回 40100，角色绑定或状态变化立即生效；免登录白名单 `POST /api/v1/auth/login`、`POST /api/v1/auth/refresh`、`POST /api/v1/auth/logout`（按 HTTP 方法 + 完整路由模板匹配；登出无有效 access token 也可凭 refresh Cookie 清理会话）
5. `middleware.Permission()`：使用 Auth 实时加载的角色；`super_admin` 直接放行（同样要求用户实时启用）；登录即可白名单 `loginOnlyRoutes`（`GET /api/v1/auth/codes`、`GET /api/v1/user/info`、`PUT /api/v1/user/profile`、`PUT /api/v1/user/password`、`GET /api/v1/menu/all`、`GET /api/v1/system/stats`、`GET /api/v1/system/dicts/{typeCode}`，按 method + 完整路由模板精确匹配）只要求登录；其余按 `(method, 路由模板)` 查 `cl_api`，未登记接口默认拒绝（40300），仅 `loginOnlyRoutes` 白名单与 `super_admin` 例外；已登记接口需当前用户任一 `status=1` 的角色绑定 `cl_role_api`，失败返回 40300

路由模板通过 `currentRoute(r)` 从 `r.GetServeHandler().Handler.Router.Uri` 获取（如 `/api/v1/system/users/{id}`，未命中路由时为空），与 `cl_api.path` 存储形式一致。未匹配路由不会执行 Auth/Permission，直接由全局 CORS/RequestLog/Response 返回统一 404 JSON。

## 接口同步与默认角色绑定

- 路由扫描由 `internal/pkg/routeinfo.FromServer` 完成：只收集 `/api/v1/` 前缀、method 为 `GET/POST/PUT/DELETE/PATCH`、非中间件/非 hook/非通配符的路由，按 `(method, path)` 去重；`cl_api.path` 保存完整路由模板（如 `/api/v1/system/users/{id}`）。
- 启动同步（`app.syncApiOnStart: true`，由 `apiSyncPlugin` 在 preBind 后、监听前执行）和 `POST /api/v1/system/apis/sync` 共用 `internal/logic/api.SyncWithServer`：事务内只插入缺失的 `(method, path)`，不删除手工维护的记录，随后调用 `seed.EnsureDefaultRoleAPIBindings`；若本次扫描未发现任何业务路由则返回错误并阻止启动。
- 默认绑定：`admin` 绑定全部 `cl_api`；`user` 精确绑定 8 条登录/只读接口（`GET /api/v1/auth/codes`、`POST /api/v1/auth/logout`、`GET /api/v1/user/info`、`GET /api/v1/menu/all`、`GET /api/v1/system/stats`、`GET /api/v1/system/dicts/{typeCode}`、`GET /api/v1/example/articles`、`GET /api/v1/example/articles/{id}`）；尚未注册的路由会跳过，重复同步幂等；未登记 `cl_api` 的受保护接口默认返回 `40300`（fail-closed），同步完成前不会对普通登录用户放行。

## 鉴权与令牌

1. `POST /api/v1/auth/login` → 返回 `{accessToken}` 并下发 HttpOnly Cookie `clavis_refresh_token`
2. 后续请求携带 `Authorization: Bearer <accessToken>`
3. access token 过期/无效 → HTTP 401 → 前端自动 `POST /api/v1/auth/refresh` 换取新 token 并重放请求；失败则登出
4. 权限判定：按当前实时启用角色 → `cl_role_api` → `cl_api`；`super_admin` 角色直接放行（基于实时用户状态）
5. 按钮级权限码：`/auth/codes` 返回当前用户所有可用菜单节点的 `permission`（去重排序；`super_admin` 取全部启用菜单，其余按启用角色绑定）

JWT 使用 HS256：access payload 含 `uid, username, roles[], typ=access, iss=clavis, sub=uid, jti, iat, exp`（默认 30 分钟）；refresh 同理 `typ=refresh`（默认 7 天）。`roles[]` 仅保留兼容/审计，授权判定以 Auth 中间件实时查询的用户状态与启用角色为准。黑名单 jti 默认存 gcache，`redis.address` 非空时改用 Redis；Auth 中间件检查黑名单；未认证统一 40100 / HTTP 401。

- 默认种子管理员 `admin / 123456`（bcrypt 存储，首次登录后修改）；登录校验用户名 + bcrypt 密码并拒绝禁用用户，错误密码或禁用用户统一返回 `10000` 业务错误与中文提示；refresh Cookie 名为 `clavis_refresh_token`（Path=/api/v1/auth、HttpOnly、SameSite=Lax、`Secure` 由配置控制）。
- `POST /api/v1/auth/refresh` 读取 Cookie 并原子消费旧 refresh 的 jti（`ConsumeRefreshToken`，gcache 加锁 / Redis `SET NX EX`），只有消费成功的请求才重新签发 access + refresh 并轮换 Cookie，返回纯字符串新 access token；旧 refresh 重放或并发重放返回 40100。
- `POST /api/v1/auth/logout` 为公开接口：吊销可解析的 refresh 与 Authorization access，两者均写入黑名单成功后才清除 Cookie；access token 缺失/失效时仍可凭 refresh Cookie 撤销会话并清 Cookie；可解析令牌吊销失败时返回错误并保留 Cookie，无效或缺失令牌忽略；`GET /api/v1/user/info` 返回用户信息（`homePath` 取当前角色首个可访问的页面路径（隐藏节点自身不作为候选，但仍遍历其可见子节点；无可见页面时回退 `/dashboard/index`））；`GET /api/v1/menu/all` 返回按角色过滤的 Vben 路由树（仅 catalog/menu 节点，按 order 排序）。
- 授权实时性：每次受保护请求由 Auth 中间件实时查询 `cl_user`（未软删且 `status=1`）与启用角色；用户被禁用/软删后旧 access token 立即返回 40100，角色绑定或角色状态变更立即按新角色判定，`super_admin` 绕过同样要求用户实时启用；`super_admin` 角色不可禁用，内置管理员账号 `admin` 不可删除/禁用且必须保留 `super_admin` 绑定。

## 前端架构

- 前端位于 `web/`，基于 Vue Vben Admin 5.7.0 裁剪为单应用 `web/apps/web-ele`（Element Plus），保留 `packages/`、`internal/` 以便同步上游；`web/LICENSE` 与 `web/README.md` 记录上游基线（v5.7.0 / commit `63a38dce49ba109f61607994e21ba921d8e970e9`）、许可与修改清单。
- 启动：加载 `preferences.ts` 覆盖（`accessMode: 'backend'`、`enableRefreshToken: true`、默认首页 `/dashboard/index`、本地 logo `/clavis-logo.svg` 与头像 `/clavis-avatar.svg`）→ 路由守卫校验登录 → `getAllMenusApi` 取后端菜单树 → `router/access.ts` 用 `import.meta.glob('../views/**/*.vue')` 匹配 `component` 生成动态路由 → 渲染页面。
- 认证：`api/core/auth.ts` 负责登录/刷新/登出/权限码；`requestClient` 自动解包 `{code,message,data}`，401 触发 `refreshTokenApi`（后端返回纯字符串并轮换 Cookie）；`loginApi`、`refreshTokenApi` 与 `logoutApi` 均启用 `withCredentials: true`，`logoutApi` 通过 `baseRequestClient` 附带 `Authorization: Bearer <access>` 调用 `/auth/logout`，确保后端同时吊销 access 与 refresh；登出仅在服务端成功后清空本地 stores 并跳转登录页，失败时提示并保留本地状态与 Cookie。
- 页面与 API：`views/dashboard/index.vue`（统计卡片）、`views/system/{user,role,menu,api,dict}/index.vue`、`views/example/article/index.vue`；接口集中在 `api/system/*.ts` 与 `api/example/article.ts`；按钮权限统一用 `v-access:code`；登录后进入后端 `user/info.homePath` 指向的首个可访问页面；用户页在无 `system:role:list` 权限码时不请求角色列表，角色列回退显示角色 ID。
- 菜单标题：`/menu/all` 返回的 `meta.title` 取 `cl_menu.name`；前端 `api/core/menu.ts` 通过 `MENU_TITLE_KEYS` 将内置 10 个菜单名映射为 `menu.*` i18n key，从而随中英文切换（侧边栏、面包屑、角色菜单树一致）；自定义菜单/未命中项原样显示 `meta.title`，菜单模型暂无多语言标题字段。
- 国际化：页面、布局、表头、按钮、表单校验、弹窗与提示使用 `page.*` / `menu.*` 语言包（`web/apps/web-ele/src/locales/langs/{zh-CN,en-US}/`），切换语言即时更新；`@vben/preferences` 初始化合并顺序修正为「显式 overrides > 本地缓存 > 默认值」，语言、主题等偏好刷新或直达 URL 后保留。
- 安全基线：生产构建移除第三方统计脚本与 `window` 运行时配置注入（`_app.config.js` / `_VBEN_ADMIN_PRO_APP_CONF_`），应用配置仅来自 Vite env；删除 `SecureLS`（Pinia 持久化直接使用 `localStorage`）与上游演示路由、About/Profile 页面、demos 语言包；`Makefile license-check` 与 `scripts/check-docs.mjs` 对统计脚本、运行时配置注入、演示/品牌残留、lockfile 残留与版本文档口径做校验。
- 开发代理：`web/apps/web-ele/vite.config.ts` 将 `/api` 代理到 `http://127.0.0.1:8000`；前端接口前缀 `VITE_GLOB_API_URL=/api/v1`。
- 工具链与 CI：Node `^22.18.0 || ^24.0.0`、pnpm `10.33.4`；`web` CI job 用 Node 24 + pnpm 10.33.4 执行 `pnpm install --frozen-lockfile`、`pnpm check:type`、`pnpm build:ele`。详细说明见 [前端开发指南](./frontend.md)。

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
