# 前端开发指南

技术栈：Vue Vben Admin 5.7.0（裁剪为单应用 `apps/web-ele`，上游基线 v5.7.0 / commit `63a38dce49ba109f61607994e21ba921d8e970e9`）+ Element Plus + Vue 3 + Vite + TypeScript + pnpm 10.33.4。

## 目录（关键部分）

```
web/
├── apps/web-ele/
│   ├── src/
│   │   ├── api/                 # 接口层：core/、system/、example/
│   │   │   ├── request.ts       # requestClient / baseRequestClient
│   │   │   ├── core/            # auth.ts、user.ts、menu.ts
│   │   │   ├── system/          # user.ts、role.ts、menu.ts、api.ts、dict.ts、stats.ts
│   │   │   └── example/article.ts
│   │   ├── router/              # access.ts（import.meta.glob 收录视图）、guard.ts、routes/
│   │   ├── adapter/             # vxe-table.ts（CellTag/CellSwitch/CellOperation 渲染器）、component/（表单组件适配）
│   │   ├── views/
│   │   │   ├── _core/           # 登录、错误页等内置页
│   │   │   ├── dashboard/index.vue
│   │   │   ├── system/{user,role,menu,api,dict}/  # index.vue + data.ts + modules/*.vue
│   │   │   └── example/article/  # index.vue + data.ts + modules/form.vue
│   │   ├── locales/             # 中英文语言包（langs/{zh-CN,en-US}/*.json，含 menu.json、page.json）
│   │   ├── preferences.ts       # 项目偏好覆盖
│   │   └── ...
│   ├── .env.development         # 显式 VITE_APP_TITLE / VITE_APP_NAMESPACE，VITE_GLOB_API_URL=/api/v1、VITE_NITRO_MOCK=false、VITE_PORT=5777
│   ├── .env.production          # 显式 VITE_APP_TITLE / VITE_APP_NAMESPACE，VITE_GLOB_API_URL=/api/v1
│   ├── public/                  # clavis-logo.svg、clavis-avatar.svg 等静态资源
│   ├── vite.config.ts           # 开发代理 /api -> http://127.0.0.1:8000
│   └── package.json
├── packages/                    # Vben 内核包（非必要不改，保留上游版权）
├── internal/                    # Vben 构建配置（非必要不改）
├── pnpm-workspace.yaml
├── README.md                    # 上游基线、裁剪与修改清单、同步上游方法
└── LICENSE                      # 上游 Vben MIT 许可证（必须保留）
```

`web/apps/web-ele/.env` 被根 `.gitignore` 忽略，仅用于本机覆盖、不纳入版本控制；仓库内默认值由 `.env.development` / `.env.production` 提供。

环境要求：Node `^22.18.0 || ^24.0.0`（Vben v5.7.0 `engines`），pnpm `10.33.4`（`packageManager` 字段；可用 `corepack enable` 或 `npx -y pnpm@10.33.4`）。

## 页面与路由

路由由后端 `GET /api/v1/menu/all` 动态下发（`app.accessMode: 'backend'`），`component` 路径规则为 `/<module>/<page>/index` → `src/views/<module>/<page>/index.vue`。

| 页面 | 路由 | 视图文件 | 主要能力 |
|---|---|---|---|
| 登录 | `/auth/login` | `views/_core/authentication/login.vue` | 账号密码登录，隐藏二维码/注册/手机登录入口 |
| 个人中心 | `/profile`（核心路由，登录后访问） | `views/_core/profile/index.vue` | 用户下拉菜单「个人中心」入口；Vben `Profile` 布局，含基本设置（昵称/邮箱/手机号/头像/注册时间，用户名只读）、安全设置（密码/手机/邮箱绑定状态）、修改密码（校验原密码与两次输入一致）；更新后同步用户 store |
| 首页 | `/dashboard/index` | `views/dashboard/index.vue` | 欢迎卡片（头像/欢迎语/星期与日期）+ 5 项统计卡片（用户/角色/菜单/API/文章，数据来自 `GET /system/stats`） |
| 用户管理 | `/system/user` | `views/system/user/index.vue` | VxeGrid 搜索/分页 + 新增/编辑抽屉（含角色多选）、重置密码抽屉、状态开关、删除；无 `system:role:list` 时不请求角色列表（角色列回退显示角色 ID） |
| 角色管理 | `/system/role` | `views/system/role/index.vue` | VxeGrid 列表 + 新增/编辑抽屉、分配菜单（树形勾选）、分配 API（表格多选）抽屉、删除（内置角色不可删） |
| 菜单管理 | `/system/menu` | `views/system/menu/index.vue` | VxeGrid 树形表格、目录/菜单/按钮联动表单抽屉、新增子节点、删除 |
| 接口管理 | `/system/api` | `views/system/api/index.vue` | VxeGrid 搜索/分页 + 新增/编辑抽屉、删除、一键同步（`POST /system/apis/sync`） |
| 字典管理 | `/system/dict` | `views/system/dict/index.vue` | 左侧类型 VxeGrid + 右侧数据 VxeGrid 联动，类型/数据抽屉增删改 |
| 文章管理 | `/example/article` | `views/example/article/index.vue` | VxeGrid 列表、分类筛选（字典 `article_category`）、新增/编辑抽屉、删除 |

- 管理页统一采用 Vben 官方演示站风格：`Page` + `useVbenVxeGrid`（顶部搜索表单、工具栏、分页、列设置/全屏/刷新）+ `useVbenDrawer` + `useVbenForm` 抽屉表单；页面拆分为 `index.vue`（页面与联动逻辑）、`data.ts`（搜索 schema、列定义、表单 schema，操作列按权限码控制显示）、`modules/*.vue`（抽屉表单，通过 `@success` 事件刷新列表）
- `adapter/vxe-table.ts` 注册 Element Plus 渲染器：`CellTag`（状态/类型标签，支持 `type` 映射）、`CellSwitch`（状态开关，支持 `beforeChange` 与 `disabled(row)`）、`CellOperation`（行操作按钮组，支持 `edit`/`delete` 预设与自定义按钮）
- 表格交互事件放在 `useVbenVxeGrid` 顶层 `gridEvents`（如字典类型 `cellClick` 切换右侧数据），不要写进 `gridOptions`

## 关键约定

- `preferences.ts` 覆盖：`app.accessMode: 'backend'`、`app.enableRefreshToken: true`、`app.name: 'Clavis'`、`app.defaultHomePath: '/dashboard/index'`、`app.defaultAvatar: '/clavis-avatar.svg'`、`logo.source: '/clavis-logo.svg'`、`app.enableCheckUpdates: false`、版权信息 `companyName: 'Clavis'` / `companySiteLink: ''` / `enable: false`；**不覆盖 `theme.mode`**，默认跟随 Vben 默认深色主题（与官方演示站一致），顶栏切换明暗主题后通过偏好持久化；登录落地页优先使用 `GET /user/info` 返回的 `homePath`（首个可访问页面路径），`defaultHomePath` 作为兜底
- 接口前缀：`VITE_GLOB_API_URL=/api/v1`；开发服务器 `vite.config.ts` 将 `/api` 代理到 `http://127.0.0.1:8000`（不读取环境变量；改后端端口需同步改 `vite.config.ts`）
- 响应约定：`{code, message, data}`，`code === 0` 成功，由 Vben `defaultResponseInterceptor` 解开 `data`；失败时提示后端 `message`
- HTTP 401 触发自动刷新（`POST /auth/refresh` 返回纯字符串 token，同时轮换 HttpOnly refresh Cookie）；403 无权限
- 认证接口与后端对应：

| 前端函数 | 方法/路径 | 后端返回 |
|---|---|---|
| `loginApi` | `POST /auth/login` | `{ code, message, data: { accessToken } }`，并下发 `clavis_refresh_token` Cookie |
| `refreshTokenApi` | `POST /auth/refresh` | 纯字符串新 access token（不包装 JSON），使用 `baseRequestClient` 读取 `AxiosResponse.data` |
| `logoutApi` | `POST /auth/logout` | `{ code, message, data: {} }`；使用 `baseRequestClient` 并手动附带 `Authorization: Bearer <accessToken>`、`withCredentials`，确保后端吊销 access 与 refresh；登出为公开接口，access token 失效时后端仍凭 refresh Cookie 撤销会话并清 Cookie |
| `getAccessCodesApi` | `GET /auth/codes` | `{ code, message, data: string[] }` |
| `getUserInfoApi` | `GET /user/info` | `{ code, message, data: UserInfo }`；含 `email`、`phone`、`createdAt` 等个人资料字段；`homePath` 为首个可访问的非隐藏页面路径（无可见页面回退 `/dashboard/index`） |
| `updateProfileApi` | `PUT /user/profile` | 登录即可：更新当前用户昵称/头像/邮箱/手机号，返回最新 `UserInfo` |
| `updatePasswordApi` | `PUT /user/password` | 登录即可：校验原密码后修改当前用户密码，返回 `{}` |
| `getAllMenusApi` | `GET /menu/all` | `{ code, message, data: RouteRecordStringComponent[] }` |

- 登出失败处理：`logout()` 仅在 `logoutApi` 成功后清空本地 stores 并跳转登录页；失败时提示「退出登录失败，请检查网络后重试」并保留本地状态与 refresh Cookie，避免假登出
- 请求失败提示直接使用后端 `message`；列表页使用 Vben `Page` + `useVbenVxeGrid`，表单使用 `useVbenDrawer` + `useVbenForm` 抽屉，表格单元格与基础控件使用 Element Plus，组件按需手动导入（element-plus 样式由 `unplugin-element-plus` 注入）
- 顶栏「偏好设置」齿轮按钮打开 Vben 偏好设置抽屉（外观/布局/快捷键/通用）：主题与内置主题、圆角、字体大小、布局与侧边栏/顶栏/导航/面包屑、标签栏风格（谷歌/卡片/朴素/轻快）、小部件位置与拖拽排序（顶栏/用户下拉窗/不显示，含全局搜索、偏好设置、主题/语言切换、时区、全屏、刷新、通知、锁屏、退出登录）、快捷键（含「关闭当前窗口 Esc」，默认关闭，开启后 Esc 可关闭弹窗/抽屉/提示框）、语言/时区、动态标题、水印、页面切换动画、复制偏好设置、重置、清空缓存 & 退出登录；所有偏好实时预览并持久化到本地存储（v5.7.0 tag 的偏好设置按钮点击、小部件位置/排序、Esc 快捷键、侧边栏按钮状态等已按上游最新 `main` 同步）
- 按钮权限：`v-access:code="'system:user:create'"`（权限码必须在后端菜单/按钮节点 seed 中定义并在 `docs/permissions.md` 登记）。实际使用的权限码：

| 页面 | 按钮权限码 |
|---|---|
| 用户管理 | `system:user:create`、`system:user:update`（编辑/启停用）、`system:user:reset-password`、`system:user:delete` |
| 角色管理 | `system:role:create`、`system:role:update`、`system:role:assign`（分配菜单/分配接口）、`system:role:delete` |
| 菜单管理 | `system:menu:create`（新增/新增子节点）、`system:menu:update`、`system:menu:delete` |
| 接口管理 | `system:api:sync`、`system:api:create`、`system:api:update`、`system:api:delete` |
| 字典管理 | `system:dict:create`、`system:dict:update`、`system:dict:delete`（类型与数据共用） |
| 文章管理 | `example:article:list`（表格区域）、`example:article:create`、`example:article:update`、`example:article:delete` |

- 角色菜单分配回显只勾选叶子节点（过滤有 children 的父节点），避免父节点被直接勾选时级联勾选全部后代而误授予写按钮权限；保存时仍合并选中的半选父节点（`getCheckedKeys()` + `getHalfCheckedKeys()`）；后端 `GET /system/roles/{id}/menus` 返回 `{ menuIds: number[] }`、`GET /system/roles/{id}/apis` 返回 `{ apiIds: number[] }`
- 国际化：中英文语言包位于 `apps/web-ele/src/locales/langs/{zh-CN,en-US}/`，按文件名为命名空间（`menu.json` → `menu.*`、`page.json` → `page.*`）；页面、布局、表单校验、弹窗、提示与权限菜单树文案统一使用 `$t(...)`，禁止在模板/脚本中硬编码中文界面文案，切换语言时表单校验与页面文案即时更新
- 菜单标题本地化：后端 `/menu/all` 的 `meta.title` 取 `cl_menu.name`；前端 `api/core/menu.ts` 的 `MENU_TITLE_KEYS` 将内置 10 个菜单名（Dashboard、DashboardHome、System、SystemUser、SystemRole、SystemMenu、SystemApi、SystemDict、Example、ExampleArticle）映射为 `menu.*` i18n key，随中英文切换（侧边栏、面包屑、菜单管理树名均生效）；自定义菜单/未命中项原样显示 `meta.title`，菜单模型暂无多语言标题字段
- 语言偏好持久化：顶栏语言下拉与登录页语言切换会写入偏好；修复 `packages/@core/preferences/src/preferences.ts` 的初始化合并顺序为「显式 overrides > 本地缓存 > 默认值」，刷新或直接访问路由后保持已选语言、主题等偏好
- 安全基线：生产构建不包含第三方统计脚本，不生成/注入 window 运行时配置（`_app.config.js` / `_VBEN_ADMIN_PRO_APP_CONF_`），应用配置只来自 Vite env；Pinia 持久化直接使用 `localStorage`（不依赖 SecureLS）；已删除上游 demo 路由、About 页面与 demos 语言包；个人中心 `/profile` 为登录后可访问的核心路由（未登录跳转登录页）
- 认证 API 的 `loginApi`、`refreshTokenApi` 与 `logoutApi` 均设置 `withCredentials: true`，跨域部署时能携带 `clavis_refresh_token` Cookie
- 新增页面步骤见 [扩展指南](./extension.md#新增前端页面)

## API 层函数清单

| 模块 | 文件 | 函数 |
|---|---|---|
| 认证 | `api/core/auth.ts` | `loginApi`、`refreshTokenApi`、`logoutApi`、`getAccessCodesApi` |
| 用户信息 | `api/core/user.ts` | `getUserInfoApi`、`updateProfileApi`、`updatePasswordApi` |
| 菜单 | `api/core/menu.ts` | `getAllMenusApi` |
| 用户管理 | `api/system/user.ts` | `getUserListApi`、`getUserApi`、`createUserApi`、`updateUserApi`、`deleteUserApi`、`resetUserPasswordApi`、`updateUserStatusApi` |
| 角色管理 | `api/system/role.ts` | `getRoleListApi`、`getRoleApi`、`createRoleApi`、`updateRoleApi`、`deleteRoleApi`、`getRoleMenusApi`、`updateRoleMenusApi`、`getRoleApisApi`、`updateRoleApisApi` |
| 菜单管理 | `api/system/menu.ts` | `getMenuListApi`、`getMenuApi`、`createMenuApi`、`updateMenuApi`、`deleteMenuApi` |
| 接口管理 | `api/system/api.ts` | `getApiListApi`、`createApiApi`、`updateApiApi`、`deleteApiApi`、`syncApi` |
| 字典管理 | `api/system/dict.ts` | `getDictTypeListApi`、`createDictTypeApi`、`updateDictTypeApi`、`deleteDictTypeApi`、`getDictDataListApi`、`createDictDataApi`、`updateDictDataApi`、`deleteDictDataApi`、`getDictByTypeApi` |
| 统计 | `api/system/stats.ts` | `getStatsApi` |
| 文章 | `api/example/article.ts` | `getArticleListApi`、`getArticleApi`、`createArticleApi`、`updateArticleApi`、`deleteArticleApi` |

## 开发命令

```bash
cd web
npx -y pnpm@10.33.4 install --frozen-lockfile   # 或已启用 corepack 时用 pnpm install
npx -y pnpm@10.33.4 dev:ele                     # 开发（:5777）
npx -y pnpm@10.33.4 check:type                  # 类型检查（turbo run typecheck）
npx -y pnpm@10.33.4 build:ele                   # 构建 web-ele
```

本机若已通过 corepack 启用项目声明的 pnpm 10.33.4，可直接使用 `pnpm`。

## 常见问题

- **pnpm 版本不对**：在 `web/` 执行 `corepack enable`，或统一用 `npx -y pnpm@10.33.4 <command>`；不要用 pnpm 11 生成锁文件（会改动 `pnpm-lock.yaml` 格式）
- **安装依赖时触发 lefthook**：CI 或脚本中设置 `CI=true`，例如 `CI=true npx -y pnpm@10.33.4 install --frozen-lockfile`
- **首次访问页面出现 Vite 504 Outdated Optimize Dep / 动态模块加载失败**：Vite 首次预构建依赖尚未完成，等待预构建后刷新页面即可；如仍复现，删除 `web/node_modules/.vite` 重启开发服务器
- **接口 401 循环**：确认 `server/.env` 或进程环境已设置 `jwt.secret`，且后端监听地址与 `vite.config.ts` 的代理目标 `http://127.0.0.1:8000` 一致
- **跨域被拒**：默认只允许 `http://localhost:5777,http://127.0.0.1:5777`；使用其他端口时在 `cors.allowOrigins` 添加显式来源（不要用 `*`，`*` 不发送 credentials，refresh Cookie 无法携带）
- **菜单/页面 403**：新接口需先同步 `cl_api` 并在角色管理中分配 API；菜单节点需在角色中分配菜单权限
- **自定义菜单名称不随语言切换**：内置菜单已通过 `MENU_TITLE_KEYS` 映射 `menu.*` 支持中英文（种子中英文名仍会被翻译）；自定义菜单及按钮标题直接显示 `cl_menu.name` 原值，`cl_menu` 暂无多语言标题字段，如需多语言标题需扩展菜单模型/接口
