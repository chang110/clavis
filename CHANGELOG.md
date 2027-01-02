# Changelog

本项目遵循 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.1.0/) 与 [语义化版本](https://semver.org/lang/zh-CN/)。

## [Unreleased]

### Added

- 个人中心：用户下拉菜单新增「个人中心」入口与 `/profile` 核心路由（登录后可访问，未登录跳转登录页），页面采用 Vben `Profile` 布局，含基本设置（昵称/邮箱/手机号/头像，用户名与注册时间只读）、安全设置（密码/手机/邮箱绑定状态）与修改密码（校验原密码、新密码长度与两次输入一致），更新后同步用户 store；后端新增 `PUT /api/v1/user/profile`、`PUT /api/v1/user/password`（均登录即可访问），`GET /api/v1/user/info` 补充 `email`/`phone`/`createdAt` 字段，并补充集成测试
- 前端页面统一复刻 Vben 官方演示站风格：用户/角色/菜单/接口/字典/文章页改为 `Page` + `useVbenVxeGrid`（搜索表单/工具栏/分页/列设置/全屏/刷新）+ `useVbenDrawer` + `useVbenForm` 抽屉，页面拆分为 `index.vue` + `data.ts` + `modules/*.vue`；首页改为欢迎卡片 + 统计卡片；`adapter/vxe-table.ts` 新增 `CellTag` / `CellSwitch` / `CellOperation` 渲染器；`page.json` 补充通用关键词、列标题、修改、新增下级等文案
- 前端完整国际化：新增中英文语言包 `menu.json` / `page.json`（`web/apps/web-ele/src/locales/langs/{zh-CN,en-US}/`），登录页、布局、首页、用户/角色/菜单/接口/字典/文章页面的表头、按钮、弹窗、表单校验、占位与提示统一使用 `$t(...)`；内置菜单标题通过 `MENU_TITLE_KEYS` 随语言切换（侧边栏、面包屑、角色菜单树一致），自定义菜单保留原名称

### Changed

- 默认主题改为跟随 Vben 默认深色（`preferences.ts` 不再覆盖 `theme.mode`，与官方演示站一致），顶栏明暗主题切换仍通过偏好持久化

### Fixed

- 偏好设置功能对齐上游最新版：回移上游修复并同步偏好设置能力——顶栏齿轮按钮绑定 `@click` 打开抽屉并补充 `aria-label`；小部件支持位置（顶栏/用户下拉窗/不显示）与拖拽排序，新增顶栏锁屏/退出登录按钮；快捷键新增「关闭当前窗口 Esc」（控制弹窗/抽屉 Esc 关闭）；修复侧边栏「显示按钮」勾选状态与真实按钮不一致；偏好数组字段使用 `mergeWithArrayOverride` 避免重复追加，并清理历史脏数据；修复语言切换与偏好持久化
- 修复语言切换与偏好持久化：`@vben/preferences` 初始化合并顺序改为「显式 overrides > 本地缓存 > 默认值」，刷新或直接访问路由后保持已选语言/主题；修复中英文切换后菜单标题、页面表头与按钮文案不一致的问题；同步前端/架构/设计文档与前端 README

## [0.1.0] - 2027-01-02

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
- 阶段 3 服务端业务：认证（登录、刷新轮换、登出、权限码、用户信息、菜单路由树）、系统管理（用户、角色、菜单、API、字典、统计）与示例文章 CRUD 接口（`server/api`、`internal/controller`、`internal/logic`、`internal/service`）
- 内置系统种子（`seed_system.go`）：`super_admin`/`admin`/`user` 角色、37 个菜单节点（含 27 个权限码）、2 个字典类型/5 条字典数据、默认管理员 `admin / 123456` 与角色菜单绑定；示例文章种子（`seed_example.go`，3 篇，按标题含软删除判重）
- 接口同步：启动时 `app.syncApiOnStart` 或手动 `POST /api/v1/system/apis/sync` 补齐缺失 `cl_api` 路由（只增不删、幂等），并默认绑定 `admin` 全部 API、`user` 8 条登录/只读 API
- `server/hack/smoke.sh` 冒烟脚本（登录 → 权限码 → 示例列表 → 创建/删除文章）与真实 HTTP + 临时 SQLite 集成测试（认证/RBAC/系统模块/字典/统计/示例/种子幂等/同步）
- 文档收口：扩展指南以 example/article 为实证，同步后端/架构/权限/数据库/配置/开发/路线图文档与 README
- 阶段 4 前端集成：Vben Admin v5.7.0 裁剪为单应用 `web/apps/web-ele`（保留 `web/LICENSE`、`web/README.md` 记录上游基线与修改清单），偏好/环境/开发代理调整，API 层（认证、系统模块、文章）与 8 个页面（登录、首页统计、用户、角色、菜单、接口、字典、文章）
- 前端 CI `web` job（Node 24 + pnpm 10.33.4：`install --frozen-lockfile`、`check:type`、`build:ele`）、`Makefile license-check` 增加 `web/LICENSE`/`web/README.md` 校验、`THIRD_PARTY_NOTICES.md` 补充 npm 依赖与 Go bcrypt 依赖说明
- 前端端到端冒烟：Playwright 真实浏览器覆盖登录、首页统计与用户/角色/菜单/接口/字典/文章六组 CRUD/分配/同步，全部通过且无控制台错误与 500
- 前端构建安全基线：移除生产 HTML 的第三方统计脚本与 `window` 运行时配置注入（`_app.config.js` / `_VBEN_ADMIN_PRO_APP_CONF_`），移除 `SecureLS`（Pinia 持久化直接使用 `localStorage`）；登录/刷新请求启用 `withCredentials: true`；删除上游演示路由、About/Profile 页面、demos 语言包与个人中心入口模板
- 阶段 5 自动化验收：新增 `server/internal/cmd/acceptance_test.go` 的 `TestAcceptanceReadonlyRole`，以真实 HTTP + 临时 SQLite 固定设计 §6.4 第 5 步只读角色场景（绑定 `System`/`SystemUser` 菜单、`SystemUserList` 只读按钮与 `GET /api/v1/system/users` API；`/auth/codes` 仅 `system:user:list`、`/menu/all` 仅用户管理、`/user/info.homePath=/system/user`、列表 200、写接口与未授权接口 403/40300 且不落库）
- 阶段 5 真实端到端验收：临时 SQLite 连续两次 `db:init` 幂等、`server/hack/smoke.sh` 输出 `SMOKE OK`、Playwright 浏览器验收管理员 7 个菜单页面与只读角色用户管理页（只读菜单、无新增按钮、直连写接口 403/40300），无 500 与页面异常；临时进程/库/配置均已清理
- 阶段 6 部署模板：`deploy/docker-compose.yml`（MySQL 8.4 + 可选 Redis 7 + server + web，健康检查/命名卷/必填环境变量）、`deploy/Dockerfile.server`、`deploy/Dockerfile.web`、`deploy/nginx.conf`、`deploy/.env.example` 与根 `.dockerignore`，镜像/静态产物随附 `LICENSE`、`THIRD_PARTY_NOTICES.md` 与 `web/LICENSE`
- 部署模板校验：`scripts/check-deploy.mjs` 与 `make deploy-check`（静态契约检查 + 可用时 `docker compose config -q`），接入 CI `docs-check`

### Changed

- `app.syncApiOnStart` 启动接口同步已生效并补充默认角色 API 绑定，同步失败阻止启动；默认 CORS 来源为本地 5777，仅显式来源发送 credentials
- 更新 `docs/development.md`、`docs/configuration.md`、`docs/architecture.md`、`docs/database.md`、`docs/permissions.md` 与 README 中英文的阶段 3 现状、默认管理员、种子与冒烟说明
- 清理已删除应用的 `pnpm-workspace.yaml` catalog 与 `pnpm-lock.yaml` 残留（ant-design-vue/antdv-next/naive-ui/tdesign-vue-next/secure-ls/vitepress 等）；`AGENTS.md`/`CONTRIBUTING.md` 与 `docs/frontend.md`/设计说明的 Node/pnpm 版本口径统一为 `^22.18.0 || ^24.0.0` / pnpm `10.33.4`，`check-docs` 增加版本文档一致性校验
- 更新 `docs/frontend.md` 为已落地实况、`docs/extension.md` 补前端页面/API 实证与约定头、`docs/architecture.md`/`docs/roadmap.md`/`docs/development.md`/`docs/configuration.md`/设计说明与 README 同步阶段 4 现状；Node/pnpm 版本口径统一为 `^22.18.0 || ^24.0.0` / pnpm `10.33.4`
- 阶段 5 文档校对：`docs/configuration.md` 配置行为标题统一为「运行时配置行为」并补充前端标题/命名空间变量；`docs/development.md` 说明 `go test ./...` 含只读角色验收测试；设计说明补阶段 5 第 5 步落地与状态；`docs/roadmap.md` 标注阶段 5 验收进度、部署模板与文档定稿继续留阶段 6
- 阶段 5 验收修复同步文档：`docs/architecture.md`、`docs/frontend.md`、`docs/roadmap.md` 与设计说明更新 `user/info.homePath` 动态首页路径与用户页角色列表权限门控，阶段 5 计划记录实际验收结果
- 阶段 6 部署文档落地：`docs/deployment.md` 由占位改为完整部署指南（Compose 快速开始、环境变量、可选 Redis、首次初始化、HTTPS/Nginx、升级回滚、备份恢复、许可证与排查），并更新部署模板校验入口

- 0.1.0 文档定稿：README/README.en、CONTRIBUTING、AGENTS、`docs/development.md`、`docs/configuration.md`、`docs/roadmap.md` 与设计说明同步发布状态、部署快速开始、环境变量与阶段 6 实况

### Fixed

- 阶段 6 部署走查修复：修正 Compose 入口（`entrypoint: ["/bin/sh", "-c"]` + `command` 串行执行 `db:init` 与主进程）及 server/web healthcheck（wget `-Y off` 避免容器代理使 127.0.0.1 健康检查返回 404）；Nginx 改用 Docker DNS 动态解析上游避免 server 容器重建后 502；移除 Dockerfile 未使用的 `# syntax` 指令避免拉取外部 dockerfile frontend 失败；同步 `scripts/check-deploy.mjs` 断言与部署文档
- 统一响应中间件修复框架错误、panic 与未匹配路由路径：错误优先于已写缓冲，框架错误归一化为 40000/40400/50000，5xx 对外仅返回通用文案并记录完整错误；CORS/RequestLog/Response 改为全局中间件以覆盖未匹配路由与方法不匹配；移除对 Redis 适配器的隐式依赖并补充黑名单 Redis 客户端测试
- 处理 PR 评审：CORS 默认改为显式本地来源，仅显式来源发送 credentials（`*` 不再允许 credentials）；错误响应 `data` 恒为 `null`；已写缓冲的非 200 响应同样归一化并脱敏；Auth 免登录白名单按 HTTP 方法 + 路由模板匹配；Redis 黑名单 TTL 向上取整且至少 1 秒；同步架构/配置/部署/后端文档与设计示例并补充对应测试
- 处理第二轮 PR 评审：`jwt.secret` 改为必填且至少 32 字节，拒绝空值、公开占位值与过短密钥（`config.yaml` 默认留空，同步配置/开发/部署文档与设计说明）；计划中的 Response/Auth/CORS 示例与最终实现对齐，避免重新引入错误数据泄露、公开路由绕过与不安全 CORS 默认值
- 处理阶段 3 整分支评审：启动接口同步改由 `apiSyncPlugin` 在 GoFrame preBind 路由绑定后、开始监听前执行（未发现业务路由视为启动异常），修复首次部署 RBAC 不生效；refresh 改为原子消费旧 jti（gcache 加锁 / Redis `SET NX EX`）防止并发重放；登出对可解析令牌的黑名单写失败返回错误并保留 Cookie；用户创建/重置密码校验 bcrypt 72 字节上限并返回 40000；同步架构/配置/权限/后端文档、设计说明与计划
- 处理阶段 3 PR 评审：Auth 中间件实时校验 `cl_user`（未软删且 `status=1`）并加载启用角色，禁用/软删/角色变更对旧 access token 立即生效（`super_admin` 绕过同受实时状态约束）；字典类型/数据更新 `status` 改为 `*int` + `required` + nil 校验，缺省不再静默禁用；内置角色 `super_admin`/`admin`/`user` 统一禁止删除与修改 code；用户名在 trim 后按 3–32 位校验；同步架构/后端/权限/扩展文档与设计说明
- 处理阶段 3 PR 第二轮评审：禁止禁用 `super_admin` 角色与内置管理员账号 `admin`（完整更新与启停用接口同时拦截），避免唯一管理员被锁死；同步架构/后端/权限/扩展文档与设计说明，并补充对应测试
- 处理阶段 3 PR 第三轮评审：Permission 改为 fail-closed，未登记 `cl_api` 的受保护接口默认拒绝 40300（仅 `loginOnlyRoutes` 白名单与 `super_admin` 放行），避免关闭启动同步或 API 管理改名/删除后普通登录用户越权访问；同步权限/架构/后端/扩展/配置文档、设计说明与计划，并补充对应测试
- 阶段 4 冒烟修复：角色分配菜单/接口前端按后端 `{menuIds}` / `{apiIds}` 包装对象解包（`api/system/role.ts` 增加 `MenuBinding`/`ApiBinding`，`views/system/role/index.vue` 使用包装字段），修复分配对话框打开异常与勾选不持久化
- 处理阶段 4 整分支评审：角色分配菜单回显只勾选叶子节点（避免父节点级联勾选全部后代，导致只读角色被授予写按钮权限）；移除生产统计脚本/运行时配置注入/SecureLS/演示路由/About/Profile/个人中心入口；登录与刷新启用 withCredentials；补齐 Makefile/check-docs 安全、品牌、lockfile 与版本口径校验；菜单标题英文作为已知限制写入设计说明
- 处理阶段 4 PR 评审：`POST /api/v1/auth/logout` 改为公开接口，access token 缺失/失效时仍可凭 refresh Cookie 撤销并清 Cookie，前端登出仅在后端成功后清空本地状态、失败时提示并保留会话；`.env.development`/`.env.production` 显式声明 `VITE_APP_TITLE`/`VITE_APP_NAMESPACE`；删除残留的 `.gitpod.yml` 与引用已删 `playground/dist` 的 `web/scripts/deploy`（移除 `build:docker` 脚本）；同步前端/架构/后端/权限/扩展文档与设计说明
- 阶段 5 整分支评审修复：`TestAcceptanceReadonlyRole` 增强 `menu/all` 断言（校验 `SystemUser` 无子节点，按钮节点不进入路由树），移除无效的 `Name == button` 检查
- 阶段 5 浏览器验收修复：只读角色登录原固定跳转 `/dashboard/index` 导致 404，改为按当前角色可见菜单动态计算 `user/info.homePath`（首个可访问非隐藏页面，缺省 `/dashboard/index`，新增 `firstMenuPath` 单测）；只读用户访问用户管理页时若无 `system:role:list` 则跳过角色列表请求并回退显示角色 ID，避免多余 403
- 处理阶段 5 PR 评审：`firstMenuPath` 先遍历子节点再跳过隐藏节点自身，隐藏目录下的可见子页面可正确作为首页路径并补充单测；修正配置文档中 `VITE_APP_TITLE` / `VITE_APP_NAMESPACE` 的配置文件来源（仅 `.env.development` / `.env.production`，`.env` 被忽略）
- 处理阶段 6 PR 评审：修正部署/配置文档与计划中 MySQL DSN 密码需 URL 编码的错误说明，明确密码按字面值放入 DSN、原生驱动不做 URL 解码，推荐使用 hex 随机密码避免 Compose/.env 插值边界；同步 `docs/configuration.md`、`docs/deployment.md` 与阶段 6 计划
