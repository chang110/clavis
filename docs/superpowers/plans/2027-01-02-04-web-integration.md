# Stage 4 Web Integration Implementation Plan

> **Goal:** 将 Vben Admin v5.7.0 裁剪并集成为 Clavis 前端单应用 `web/apps/web-ele`，接入后端认证、动态菜单/权限与全部业务页面，使登录后首页及六个业务模块页面可用、类型检查与构建通过、文档与 CI 同步。

> **Architecture:** 保留 Vben monorepo 的 `packages/`、`internal/` 与 `apps/web-ele`，删除其它应用与上游站点物料；后端鉴权态（JWT + refresh Cookie）与 `/menu/all` 路由树驱动 Vben `accessMode: 'backend'`；页面使用 Element Plus 组件与 Vben 请求客户端，API 按模块放在 `src/api/<module>`；无新增前端路由配置文件，新增页面由后端菜单 `component` 自动映射。

> **Tech Stack:** Vue 3 + TypeScript + Vite + Element Plus + Pinia + Vue Router（Vben Admin v5.7.0 基线）+ pnpm 10.33.4。

> **Spec:** `docs/superpowers/specs/2027-01-01-clavis-design.md`（`3.1、`4.4–`4.6、`5.1–`5.3、`6.2–`6.4、`7 阶段 4、`12.3）。

> **Global Constraints:**
> - 仓库内不出现其它开源 admin 框架的品牌文案/路由/菜单；保留 `web/LICENSE` 与 Vben 版权注释，`packages/`、`internal/` 非必要不改。
> - 所有 `web/apps/web-ele/src/views/**/index.vue`、`preferences.ts`、`router/*.ts`、`api/request.ts`、`api/core/*.ts`、`.env.*` 前 40 行必须有「约定」中文注释头；新增 API 文件与登录页同样补约定头。
> - 文档与 CHANGELOG 同提交；`docs/frontend.md`、`docs/extension.md`、`docs/development.md`、`README`、`THIRD_PARTY_NOTICES.md` 等同步；不手改生成文件。
> - 前端不引入单元测试框架（设计 `6.2）；以 `pnpm check:type`、`pnpm build:ele`、`node scripts/check-docs.mjs`、`make license-check` 与 Task 8 真实浏览器冒烟为验证。
> - **基线裁定：** Vben v5.7.0 tag 实际 `engines.node = "^22.18.0 || ^24.0.0"`、`packageManager = "pnpm@10.33.4"`；以真实基线为准，更新 docs/development.md、docs/frontend.md、设计 spec 中不实的 Node ^24.12 / pnpm 11.16.0 文案；CI 使用 pnpm 10.33.4，本机通过 `npx -y pnpm@10.33.4` 或 corepack 执行并生成 `web/pnpm-lock.yaml`。
> - 本机安装/构建设置 `CI=true` 避免 `prepare` 安装 lefthook；临时验证产物写入被忽略的 `server/tmp/`。
> - 分支 `feat/web/integration`，每个 Task 完成后提交（`feat(web): ...` / `docs: ...`）。

> **Review Focus:** Vben 裁剪后无悬空引用、无上游品牌；登录/刷新/退出链路与后端 Cookie 契约一致；8 个页面 CRUD、分页、校验、错误提示可用；按钮权限码与 `docs/permissions.md` 一致；文档/CI/许可证同步。

---

## Task 1: 裁剪 Vben 基线并补齐约定头

**Files:**
- Delete: `web/apps/web-antd`、`web/apps/web-antdv-next`、`web/apps/web-naive`、`web/apps/web-tdesign`、`web/apps/backend-mock`、`web/playground`、`web/docs`、`web/.github`、`web/.changeset`、`web/README.ja-JP.md`、`web/README.zh-CN.md`、`web/tea.yaml`、`web/vben-admin.code-workspace`、`web/apps/web-ele/src/views/demos`、`web/apps/web-ele/src/views/dashboard`、`web/apps/web-ele/.env.analyze`。
- Modify: `web/pnpm-workspace.yaml`（移除 `docs`、`playground`）；`web/package.json`（只保留 ele 相关与通用脚本：`dev:ele`、`build:ele`、`check:type`、`lint`、`format`、`bootstrap`、`clean`、`test:unit` 等，删除 antd/antdv-next/naive/tdesign/play/docs/changeset/version 等指向已删应用的脚本；可保留或移除 `build:analyze` 与对应 `.env.analyze`）；`web/README.md` 重写为 Clavis 前端说明（上游基线 v5.7.0 来源/commit、MIT 许可证与版权、裁剪清单、修改清单、同步上游步骤、本地开发命令）；保留 `web/LICENSE` 原文。
- Add 约定 headers（前 40 行）到裁剪后所有 check-docs glob 命中的既有文件：`preferences.ts`、`router/{access,guard,index}.ts`、`api/request.ts`、`api/core/{auth,menu,user,index}.ts`、`views/_core/{about,profile}/index.vue`、`views/_core/fallback/{coming-soon,forbidden,internal-error,not-found,offline}/index.vue`、`.env.development`、`.env.production`（`.env.analyze` 删除）。
- Delete unused `router/routes/core.ts` 中其它登录方式对应视图只在 Task 2 删除，Task 1 保留基线可运行。

**Steps:**
1. 删除/裁剪上述目录与文件；整理 root `package.json` 脚本与 workspace；保持 `packages/`、`internal/` 最小改动，`web/LICENSE` 与 `internal/vite-config/src/plugins/license.ts` 保留。
2. 给保留且命中的文件顶部加中文约定注释（说明职责、修改入口、禁止事项、相关文档）；Vue SFC 用 `<!-- 约定 ... -->` 置于 `<script setup>` 前。
3. 检查 `web/scripts`、`turbo.json`、`web/.gitignore` 是否仍引用已删路径；保留必要脚本，修复悬空引用；确保 `.env.development`/`.env.production` 不被忽略。
4. 运行 `CI=true npx -y pnpm@10.33.4 install` 重新生成并提交 `web/pnpm-lock.yaml`；运行 `npx -y pnpm@10.33.4 check:type`、`npx -y pnpm@10.33.4 build:ele`、`node scripts/check-docs.mjs`，均须通过。
5. Commit：`feat(web): trim Vben baseline to web-ele app`。

---

## Task 2: 偏好、环境、代理与登录页

**Files:**
- Modify `web/apps/web-ele/src/preferences.ts`：`defineOverridesPreferences` 覆盖
  `app.accessMode: 'backend'`、`app.enableRefreshToken: true`、`app.name: import.meta.env.VITE_APP_TITLE || 'Clavis'`、`app.defaultHomePath: '/dashboard/index'`、`app.enableCheckUpdates: false`、`theme.mode: 'light'`、`logo.source: '/clavis-logo.svg'`（新增本地 SVG）、`app.defaultAvatar: '/clavis-avatar.svg'`（新增本地 SVG）、`copyright.enable: false` / `copyright.companyName: 'Clavis'` / `copyright.companySiteLink: ''`（避免上游 unpkg 与 Vben 品牌出现在界面）。
- Add: `web/apps/web-ele/public/clavis-logo.svg`、`web/apps/web-ele/public/clavis-avatar.svg`（简单原创 SVG）。
- Modify `web/apps/web-ele/.env`（`VITE_APP_TITLE=Clavis`、`VITE_APP_NAMESPACE=clavis-web-ele`）；`.env.development`（`VITE_GLOB_API_URL=/api/v1`、`VITE_NITRO_MOCK=false`、保留 `VITE_PORT=5777`）；`.env.production`（`VITE_GLOB_API_URL=/api/v1`、`VITE_ROUTER_HISTORY=hash` 或默认、保留 `VITE_BASE=/`、去掉上游 mock 地址）；保留约定头。
- Modify `web/apps/web-ele/vite.config.ts`：`server.proxy['/api'] = { target: 'http://127.0.0.1:8000', changeOrigin: true, ws: true }`，保留 `/api/v1` 前缀、不 rewrite；保留 ElementPlus 插件与现有 application 配置。
- Modify `web/apps/web-ele/src/router/routes/core.ts`（新增约定头）：Authentication 子路由只保留 Login（删除 CodeLogin/QrCodeLogin/ForgetPassword/Register），删除对应未用视图 `code-login.vue`、`qrcode-login.vue`、`forget-password.vue`、`register.vue`。
- Modify `web/apps/web-ele/src/views/_core/authentication/login.vue`（新增约定头）：移除 Vben mock 账号选择器与 SliderCaptcha；仅保留 username/password 字段（必填校验），提交调用 `useAuthStore().authLogin`，loading 态与错误提示沿用请求层；给 `AuthenticationLogin` 传 `:show-code-login="false"`、`:show-qrcode-login="false"`、`:show-register="false"`、`:show-forget-password="false"`、`:show-third-party-login="false"`、`:show-remember-me="false"`；标题/副标题使用 Clavis 或通用中文文案；保持登录成功跳转 `/dashboard/index`。

**Steps:**
1. 先改配置与路由并删除多余视图，运行 `npx -y pnpm@10.33.4 check:type` 应因 login.vue 尚保留 mock/验证码或缺失路由视图而暴露待改项（若类型未失败，以 `build:ele` 校验无悬空引用）。
2. 完成偏好/环境/代理/登录页简化；确认 `doRefreshToken` 读取 `resp.data` 与后端纯字符串一致（现有 request.ts 逻辑已支持，仅需保留）。
3. 运行 `npx -y pnpm@10.33.4 check:type`、`npx -y pnpm@10.33.4 build:ele`、`node scripts/check-docs.mjs`。
4. Commit：`feat(web): configure Clavis preferences, proxy and login page`。

---

## Task 3: API 层与类型

**Files:**
- Modify `web/apps/web-ele/src/api/request.ts`（约定头；确认错误拦截优先取 `message`；不改变核心行为）。
- Modify `web/apps/web-ele/src/api/core/auth.ts`（约定头；保持 `loginApi`、`refreshTokenApi`、`getAccessCodesApi`；`logoutApi` 通过 `useAccessStore().accessToken` 在 `baseRequestClient.post('/auth/logout', undefined, { withCredentials: true, headers: { Authorization: 'Bearer ' + token } })` 附带 `Authorization`，确保后端同时吊销 access/refresh；无 token 时不加头）。
- Modify `web/apps/web-ele/src/api/core/user.ts`（约定头；`getUserInfoApi` 将后端数字 `userId` 规范为字符串以符合 Vben `UserInfo` 类型）；`api/core/menu.ts`、`api/core/index.ts`（约定头）。
- Add（均带约定头，类型用 `export namespace XxxApi`）：
  - `web/apps/web-ele/src/api/system/user.ts`：`UserItem`、`ListParams`、`ListResult`、`CreateParams`、`UpdateParams`；`getUserListApi`(GET `/system/users`)、`getUserApi`(GET `/system/users/:id`)、`createUserApi`、`updateUserApi`、`deleteUserApi`、`resetUserPasswordApi`(PUT `/system/users/:id/password`)、`updateUserStatusApi`(PUT `/system/users/:id/status`)。
  - `api/system/role.ts`：`RoleItem`/分页类型；列表/详情/增改删；`getRoleMenusApi`、`updateRoleMenusApi`(PUT `/system/roles/:id/menus`, `{menuIds}`)、`getRoleApisApi`、`updateRoleApisApi`(PUT `/system/roles/:id/apis`, `{apiIds}`)。
  - `api/system/menu.ts`：`MenuItem`/`MenuListParams`/`MenuSaveParams`；列表/详情/增改删（`/system/menus`）。
  - `api/system/api.ts`：`ApiItem`/分页类型/`ApiSaveParams`；列表/增改删（`/system/apis`）与 `syncApi`(POST `/system/apis/sync`→`{added:number}`)。
  - `api/system/dict.ts`：`DictTypeItem`、`DictDataItem` 与分页/保存类型；类型 CRUD（`/system/dict-types`）、数据 CRUD（`/system/dict-data`）、`getDictByTypeApi`(GET `/system/dicts/:typeCode`)。
  - `api/system/stats.ts`：`Stats` `{userCount,roleCount,menuCount,apiCount,articleCount}`，`getStatsApi`(GET `/system/stats`)。
  - `api/example/article.ts`：`ArticleItem`/分页/保存类型；列表/详情/增改删（`/example/articles`）。

**Steps:**
1. 按后端字段契约写全请求/响应类型（数字 id、可选查询参数传 `{ params }`，`DELETE` 不传 body）；所有新增 API 文件顶部写约定。
2. 运行 `npx -y pnpm@10.33.4 check:type` 通过。
3. Commit：`feat(web): add API modules for system and example resources`。

---

## Task 4: 首页与用户管理页

**Files:**
- Add `web/apps/web-ele/src/views/dashboard/index.vue`（约定头）：`onMounted` 调 `getStatsApi` 展示 5 张统计卡片（用户数/角色数/菜单数/API 数/文章数，数字 loading/兜底 0）；展示欢迎信息（`useUserStore().userInfo?.realName || username`）；使用 Element Plus 组件与简单卡片布局，不依赖外部图标资源。
- Add `web/apps/web-ele/src/views/system/user/index.vue`（约定头）：搜索区（keyword、status 启用/禁用/全部）、新增按钮（`v-access:code="'system:user:create'"`）、表格与分页（`pageSize` 10/20/50/100，默认 20）；列：用户名、昵称、角色（由 `getRoleListApi` 拉取 `pageSize:100` 映射名称，未知显示 id）、邮箱、手机号、状态标签、创建时间、操作；行操作（编辑/重置密码/启用禁用/删除）按 `system:user:update`、`system:user:reset-password`、`system:user:delete` 用 `v-access:code` 控制。
  - 新增/编辑抽屉或对话框：新增字段 username(3–32)、password(6–64)、nickname、avatar、email、phone、status 开关、remark、roleIds 多选（角色列表）；编辑不显示 username/password，只提交可编辑字段与 roleIds；表单规则必填/长度；提交调用对应 API 并刷新列表。
  - 重置密码对话框（password 必填 6–64）；状态切换调用 `updateUserStatusApi`（内置 admin 禁用时后端会拒绝并提示，前端可对 admin 行禁用开关）；删除用 `ElMessageBox.confirm` 后调用 `deleteUserApi`；所有 `catch` 不重复弹出错误（请求层已提示）。
**Steps:**
1. 先写页面骨架（缺 API 调用会类型报错），确认 `check:type` 失败/页面未完成；再实现列表、表单、操作。
2. 运行 `npx -y pnpm@10.33.4 check:type`、`build:ele` 通过；浏览器验证可延后到 Task 8 统一冒烟。
3. Commit：`feat(web): add dashboard and user management pages`。

---

## Task 5: 角色管理页

**Files:**
- Add `web/apps/web-ele/src/views/system/role/index.vue`（约定头）：搜索 keyword/status、新增、分页表格（code/name/sort/status/remark/createdAt/操作）；新增/编辑对话框（code、name、sort、status、remark；内置角色 `super_admin`/`admin`/`user` 编辑时禁用 code，删除按钮禁用）；删除确认；按钮使用 `system:role:create/update/delete`。
  - 分配菜单对话框（`system:role:assign`）：加载 `getMenuListApi({})` 全树，`el-tree` `show-checkbox` `node-key="id"` `default-expand-all`，初始 `getRoleMenusApi` 返回 `{ menuIds: number[] }`，取 `menuIds` 调 `setCheckedKeys`；保存时合并 `getCheckedKeys()` + `getHalfCheckedKeys()` 调 `updateRoleMenusApi`，成功后关闭并提示。
  - 分配接口对话框（`system:role:assign`）：循环分页加载全部接口（`pageSize:100` 直到 `total`），`el-table` 带选择列与 `row-key="id"`；初始 `getRoleApisApi` 返回 `{ apiIds: number[] }`，取 `apiIds` 在 `nextTick` 后逐行 `toggleRowSelection`；保存取 `@selection-change` 的 ids 调 `updateRoleApisApi`；表格展示 name/method/path/group。
  - 实现调整（Task 8 冒烟修复）：后端 `GET /system/roles/{id}/menus` 与 `/apis` 返回包装对象 `{menuIds}` / `{apiIds}`，前端 `api/system/role.ts` 定义 `RoleApi.MenuBinding` / `RoleApi.ApiBinding` 并按包装解包（初版误按数组处理导致分配对话框异常）；修复后分配菜单/接口持久化冒烟通过。
  - 评审修复（整分支评审）：回显只把叶子节点传给 `setCheckedKeys`（内部仍过滤父节点 id），保存时合并 `getCheckedKeys()` 与 `getHalfCheckedKeys()`；避免 Element Plus 对非叶父节点级联勾选全部后代而误授予写权限。浏览器回归确认 `user` 角色仅含 `ExampleArticleList` 时，只读叶子与祖先半选保持、`ExampleArticleCreate/Update/Delete` 不被勾选且保存后重新打开仍不授予。
**Steps:**
1. 页面骨架类型检查失败→实现 CRUD 与两个分配对话框。
2. `check:type`、`build:ele` 通过。
3. Commit：`feat(web): add role management with menu and api assignment`。

---

## Task 6: 菜单管理页与接口管理页

**Files:**
- Add `web/apps/web-ele/src/views/system/menu/index.vue`（约定头）：筛选（keyword/status）、新增按钮（`system:menu:create`）、树形表格（`row-key="id"` `tree-props` `default-expand-all`，列 name/type 标签/icon/component/permission/path/orderNo/status/操作）；操作编辑/新增子节点/删除按 `system:menu:update/delete`；删除确认（有子节点后端返回 10000 中文提示）。
  - 新增/编辑对话框（`system:menu:create/update`）：parentId 用 `el-tree-select`（数据为菜单树去掉 button 节点，编辑时排除自身及后代，check-strictly）；type 单选 catalog/menu/button；字段联动：公共 name/orderNo/status；catalog 显示 path、component、redirect、icon、hidden；menu 显示 path、component、icon、hidden、keepAlive、affixTab；button 显示 permission（必填）与 remark 不需要；隐藏/保活/固定等提交为 0/1 数字；更新时 status 必传 0/1；编辑先 `getMenuApi(id)` 取详情。
- Add `web/apps/web-ele/src/views/system/api/index.vue`（约定头）：搜索 keyword/method/group、新增（`system:api:create`）、同步按钮（`system:api:sync`，调 `syncApi` 后提示新增条数并刷新）、分页表格（name/method/path/group/remark/createdAt/操作）；新增/编辑对话框（name、method 下拉 GET/POST/PUT/DELETE/PATCH、path 需 `/api/v1/` 前缀、remark；group 不填由后端推导）；删除确认；按钮权限按 `system:api:*` 控制。
**Steps:**
1. 实现菜单树表格、类型联动表单与接口 CRUD/同步。
2. `check:type`、`build:ele` 通过。
3. Commit：`feat(web): add menu and api management pages`。

---

## Task 7: 字典管理页与文章管理页

**Files:**
- Add `web/apps/web-ele/src/views/system/dict/index.vue`（约定头）：左右两栏卡片。左：字典类型搜索（keyword/status）、新增类型（`system:dict:create`）、类型列表（code/name/status/操作，点击行选中并加载右侧数据，高亮选中）；类型新增/编辑对话框（code、name、status 开关；更新 status 必传 0/1）、删除确认（提示级联删除数据）；右：当前选中类型的数据列表（label/value/sort/status/remark/操作，支持 keyword/status 查询与分页）、新增数据（无选中类型禁用）、编辑/删除数据（`system:dict:*`）；数据表单 typeCode 固定为当前类型，label/value/sort/status/remark；删类型后重载类型列表并清空/重选右侧。
- Add `web/apps/web-ele/src/views/example/article/index.vue`（约定头）：搜索 keyword/category（选项来自 `getDictByTypeApi('article_category')`，启用数据映射 label）/status、新增（`example:article:create`）、分页表格（title/category 显示中文 label/author/status/createdAt/操作）；新增/编辑对话框（title 必填、category 下拉、author、status 开关、content 多行文本；更新 status 必传 0/1）；编辑可先 `getArticleApi` 取详情；删除确认；按钮权限使用 `example:article:list/create/update/delete`（user 角色仅有 list 时只读表格）。
**Steps:**
1. 实现字典左右联动与文章 CRUD。
2. `check:type`、`build:ele` 通过。
3. Commit：`feat(web): add dictionary and article management pages`。

---

## Task 8: 文档、CI、许可证与端到端冒烟

**Files:**
- Modify `Makefile`（`license-check` 增加 `web/LICENSE` 存在且含 MIT、`web/README.md` 非空且含上游基线说明）。
- Modify `.github/workflows/ci.yml`：增加 `web` job（working-directory `web`，`pnpm/action-setup@v4` 使用 `10.33.4`，setup-node 24 + pnpm cache `web/pnpm-lock.yaml`），步骤：`pnpm install --frozen-lockfile`、`pnpm check:type`、`pnpm build:ele`；在 `license-check` job 或脚本中校验 `web/LICENSE`（已由 make 覆盖）；保留现有 docs/server job。
- Modify `THIRD_PARTY_NOTICES.md`：新增前端/Node 直接依赖段（Vben Admin v5.7.0 MIT 及来源、Vue、Vue Router、Pinia、Element Plus、Vite、Axios、Turbo、Vitest 等实际直接依赖与许可证，注明完整传递依赖见 `web/pnpm-lock.yaml`）。
- Modify `docs/frontend.md`：更新为已落地实况（实际目录/文件清单、页面清单与路由映射、偏好覆盖含本地 logo/头像与主题、pnpm 10.33.4/Node 版本、API 函数清单、退出登录附带 access token、按钮权限码、开发/检查/构建命令、常见问题）；删除"阶段 4 后落地"类文案。
- Modify `docs/extension.md`：移除前端页面"阶段 4 后"口径，补真实示例路径 `views/system/user/index.vue` / `api/system/user.ts` / `api/example/article.ts` 与约定头要求。
- Modify `docs/development.md`：Node/pnpm 实际版本要求（`^22.18.0 || ^24.0.0`、pnpm `10.33.4`），启动前端步骤与依赖安装（`cd web && pnpm install && pnpm dev:ele`），CI 表补 web job，常见问题更新。
- Modify `docs/configuration.md`（前端 `VITE_GLOB_API_URL=/api/v1` 与 dev 代理说明）、`docs/architecture.md`/`docs/roadmap.md`（阶段 4 状态与前端架构）、`README.md`/`README.en.md`（web 已落地、快速开始、功能特性）、`docs/superpowers/specs/2027-01-01-clavis-design.md`（同步 Node/pnpm 版本口径与已落地说明）、`docs/superpowers/plans/2027-01-02-04-web-integration.md`（如实现调整需回写）、`CHANGELOG.md`（`Unreleased` 记录前端集成、测试/文档/CI 变更）。
- 冒烟：在临时 SQLite 数据库（`server/tmp/` 下，`GF_DATABASE_DEFAULT_LINK` 指向临时文件）初始化并启动后端（默认 `:8000`；若被占用用 `GF_SERVER_ADDRESS=127.0.0.1:18000` 并临时覆盖 Vite 代理目标，冒烟后删除临时配置），启动前端 `pnpm dev:ele`（`:5777`）；用 `webapp-testing` / Playwright（浏览器可用时）执行：登录 admin/123456 → 首页 5 项统计非 0 → 用户列表/新增/编辑/重置密码/启停用/删除 → 角色新增/分配菜单/分配接口/删除 → 菜单新增目录/菜单/按钮与删除 → 接口列表/同步 → 字典类型与数据增改删 → 文章新增/编辑/删除；检查无控制台错误与 500；若浏览器不可用，明确记录原因并至少用 `curl` 验证前端页面可达、后端模拟请求完整通过，且不得宣称已完成 UI 冒烟。截图/日志放 `server/tmp/web-smoke/` 并清理临时库。
- 实际执行结果（阶段 4）：Playwright Chromium（`/root/.cache/ms-playwright/chromium-1260/chrome-linux64/chrome`）配合临时后端 `127.0.0.1:18000` 与全新 SQLite 库，六组冒烟脚本（user/role/menu/api/dict/article）全部通过，`ERRORS []`、无 500；首次打开页面的 Vite 504 Outdated Optimize Dep 为依赖预构建瞬时问题，刷新后消失；截图与日志在 `server/tmp/web-smoke/`，结束后删除临时库、临时 Vite 配置与进程。
- 评审修复回归（阶段 4）：整分支评审后修复安全基线与交互缺陷并重跑验证：生产构建重新构建 `@vben/vite-config`（避免旧 dist 残留）后 `dist/` 不含 `_app.config.js`、`hm.baidu.com`、`_VBEN_ADMIN_PRO_APP_CONF_`、`secure-ls` 等残留；浏览器回归确认登录后无个人中心入口、`user` 角色菜单分配只读回显不授予写按钮；跨域登录/刷新/登出 `withCredentials` 回归通过。
**Steps:**
1. 先跑完整基线检查（typecheck/build/docs-check/license-check）记录通过；再补文档/CI/Makefile/notices/changelog。
2. 执行端到端冒烟并修复发现的问题（若需改代码，回到对应 Task 修复测试/类型检查并按需追加提交）。
3. 最终验证命令：`cd server && gofmt -l .`（无输出）、`go vet ./...`、`go test ./... -count=1`、`go build ./...`；`cd web && npx -y pnpm@10.33.4 check:type && npx -y pnpm@10.33.4 build:ele`；根目录 `node scripts/check-docs.mjs`、`make license-check`、`git diff --check`。
4. Commit：`docs: sync stage 4 web integration docs, CI and notices`（或先 docs 提交，再按需 fix 提交）。

---

## Self-Review
- **Spec coverage：** `7 阶段 4 要求的 Vben 裁剪、偏好/环境/代理、API 层（含 refresh 字符串与 logout 吊销）、8 个页面、菜单/权限码对齐、文档/CI/许可证/CHANGELOG 均有对应 Task；`6.2/6.4 前端检查与手工验收映射到 Task 1–8。
- **Placeholder scan：** 无常量/空实现占位；每页均列出字段、API、权限码与交互。
- **Type consistency：** 所有请求/响应类型字段与后端 `server/api/**/v1/*.go`、`internal/model/*.go` 核对；页面使用 `requestClient` 自动解开 `data`，错误由拦截器提示。
- **Risk notes：** 页面使用 Element Plus 手动导入组件（bootstrap 未全局注册 Element Plus），需确保 `unplugin-element-plus` 样式注入；`el-tree-select` 需在编辑时排除自身后代；角色菜单保存需合并半选节点；刷新 401 拦截器依赖 `refreshTokenApi` 返回 AxiosResponse 的 `data` 纯字符串；CI 需固定 pnpm 版本并在 `web` 目录执行。