# Clavis 前端

本目录是 Clavis 管理后台前端，基于开源项目 Vue Vben Admin 的单应用版本裁剪而来，保留 Element Plus 技术栈与 Vben 的权限、菜单、请求、布局能力。

## 上游基线

- 来源：https://github.com/vbenjs/vue-vben-admin
- 版本标签：v5.7.0
- 基线提交：`63a38dce49ba109f61607994e21ba921d8e970e9`
- 许可证：MIT，版权归 Vben 上游作者所有，原文见本目录 `LICENSE`

## 裁剪清单

- 删除其它 UI 应用：`apps/web-antd`、`apps/web-antdv-next`、`apps/web-naive`、`apps/web-tdesign`
- 删除演示与文档站点：`apps/backend-mock`、`playground`、`docs`、`.github`、`.changeset`、`tea.yaml`、`vben-admin.code-workspace`、上游多语言 README
- 删除上游本地 Docker 部署残留 `scripts/deploy`（其 Dockerfile 仍引用已删除的 `playground/dist`）与 `.gitpod.yml`；根 `package.json` 移除 `build:docker` 脚本
- 保留单应用：`apps/web-ele`（Element Plus）
- 从 `pnpm-workspace.yaml` 移除 `docs` 与 `playground`；根 `package.json` 仅保留通用脚本与 `dev:ele` / `build:ele` / `check:type` 等
- 删除 `apps/web-ele/src/views/demos`、`src/views/_core/about`、`src/views/_core/profile`、`src/router/routes/modules/vben.ts`、`src/views/dashboard` 与 demos 语言包，替换为 Clavis 自有登录/首页与业务页面
- 保留 `LICENSE` 与 `internal/vite-config/src/plugins/license.ts`，保留 `packages/`、`internal/` 的最小改动

## Clavis 修改清单

- `apps/web-ele/src/preferences.ts`：覆盖应用名 `Clavis`、`accessMode: backend`、`enableRefreshToken: true`、首页 `/dashboard/index` 等偏好；不覆盖 `theme.mode`，默认跟随 Vben 深色主题
- `apps/web-ele/src/adapter/vxe-table.ts`：新增 Element Plus 渲染器 `CellTag`（标签）、`CellSwitch`（状态开关）、`CellOperation`（行操作按钮组）
- `apps/web-ele/src/views/`：管理页采用 Vben `Page` + `useVbenVxeGrid` + `useVbenDrawer` + `useVbenForm`，页面拆分为 `index.vue` + `data.ts` + `modules/*.vue`（用户/角色/菜单/接口/字典/文章）；首页为欢迎卡片 + 统计卡片；`views/_core/profile/index.vue` 为个人中心（Vben `Profile` 布局，基本设置/安全设置/修改密码，用户下拉菜单「个人中心」入口，`/profile` 核心路由需登录）
- `apps/web-ele/src/api/core/user.ts`：`getUserInfoApi` 返回含 `email`/`phone`/`createdAt` 的完整资料，新增 `updateProfileApi`（`PUT /user/profile`）与 `updatePasswordApi`（`PUT /user/password`）
- `apps/web-ele/.env.development` / `.env.production`：应用标题 `Clavis` 与命名空间 `clavis-web-ele` 在两处均显式声明；接口前缀 `/api/v1`，关闭 mock（`.env` 被 `.gitignore` 忽略，仅用于本机覆盖）
- `apps/web-ele/vite.config.ts`：开发代理 `/api` 转发到后端 `http://127.0.0.1:8000` 并保留前缀
- `apps/web-ele/src/api/core/auth.ts`：适配后端刷新令牌返回纯字符串，登录/刷新/登出请求启用 `withCredentials: true`；新增 `src/api/system/*`、`src/api/example/article.ts` 业务接口
- `apps/web-ele/src/views/`：登录页、首页、用户、角色、菜单、接口、字典、文章页面（管理页与首页实现见上）
- 安全清理：移除生产 HTML 第三方统计脚本、运行时配置注入（extraAppConfig / `_app.config.js`）与 `SecureLS`（Pinia 持久化改用 `localStorage`）；登录页与布局删除上游模板/演示通知/品牌链接/个人中心入口；`pnpm-workspace.yaml` 与 lockfile 清理已删除应用和依赖残留
- 国际化：新增 `apps/web-ele/src/locales/langs/{zh-CN,en-US}/{menu,page}.json`，页面/布局/表头/按钮/弹窗/校验/提示使用 `$t(...)`；`api/core/menu.ts` 的 `MENU_TITLE_KEYS` 本地化内置菜单标题（自定义菜单显示原名）；修正 `packages/@core/preferences/src/preferences.ts` 初始化合并顺序（显式 overrides > 本地缓存 > 默认值）使语言/主题等偏好在刷新与直达 URL 后保留
- 偏好设置（按上游最新 `main` 同步，v5.7.0 tag 之后的偏好能力）：`packages/effects/layouts/src/widgets/preferences/`（按钮点击打开抽屉、小部件位置与拖拽排序 `widget.vue`/`draggable-list.vue`、侧边栏按钮状态 `sidebar-buttons.ts`/`sidebar.vue`、Esc 关闭窗口快捷键 `shortcut-keys/global.vue`、重置/清空缓存适配）；`packages/@core/preferences`（`widget` 位置与 `order`、`shortcutKeys.globalEscape`、`mergeWithArrayOverride` 与数组脏数据清理、`resetPreferences({ preserveLocale })`、`diffStrict`）；`packages/@core/base/shared/src/utils/diff.ts`（`diffStrict`）；`packages/@core/ui-kit/popup-ui`（`@vben-core/preferences` 依赖、弹窗/抽屉/提示框 Esc 关闭与 `escapeKeyClose`、`globalEscapeShortcutKey` 实时同步）；`packages/effects/layouts`（顶栏/用户下拉窗按位置与顺序渲染小部件、锁屏与退出登录入口、`change-app-locale.ts`、语言/全局搜索/时区/通知组件适配）；`packages/locales`（偏好/通用文案）；`packages/effects/layouts/package.json` 增加 `sortablejs` / `@types/sortablejs` 并更新 `pnpm-lock.yaml`
- 同步更新根文档、`CHANGELOG.md`、`docs/frontend.md` 与 CI

## 同步上游

需要跟进 Vben 修复时，在临时目录获取新标签并对比裁剪前的文件，只合并 `packages/`、`internal/`、`apps/web-ele` 与根配置的最小差异：

```bash
git clone --depth 1 --branch <tag> https://github.com/vbenjs/vue-vben-admin.git /tmp/vben-upstream
# 按本文件裁剪清单比对并合并；同步后重生成 pnpm-lock.yaml 并执行类型检查与构建
```

## 本地开发

前置要求：Node ^22.18.0 || ^24.0.0，pnpm 10.33.4（可用 `corepack enable` 或 `npx -y pnpm@10.33.4`）。

```bash
cd web
pnpm install
pnpm dev:ele      # http://localhost:5777
pnpm check:type
pnpm build:ele
```

后端需先运行在 `http://127.0.0.1:8000`，默认账号 `admin / 123456`。更多约定见仓库根目录 `docs/frontend.md`、`docs/extension.md` 与 `AGENTS.md`。
