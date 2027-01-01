# 前端开发指南

技术栈：Vue Vben Admin 5.7.0（裁剪为单应用 `apps/web-ele`）+ Element Plus + Vue 3 + Vite + pnpm 11。

## 目录（关键部分）

```
web/
├── apps/web-ele/
│   ├── src/
│   │   ├── api/            # 接口层：core/（认证）、system/、example/
│   │   ├── router/         # access.ts（后端菜单驱动动态路由）
│   │   ├── views/          # 页面：<module>/<page>/index.vue
│   │   ├── preferences.ts  # 项目偏好覆盖
│   │   └── ...
│   ├── .env.development    # VITE_GLOB_API_URL=/api/v1
│   └── .env.production
├── packages/               # Vben 内核包（非必要不改）
├── internal/               # Vben 构建配置（非必要不改）
├── pnpm-workspace.yaml
└── LICENSE                 # 上游 Vben MIT 许可证（必须保留）
```

## 关键约定

- `preferences.ts` 覆盖：`app.accessMode: 'backend'`、`app.enableRefreshToken: true`、`app.name: 'Clavis'`、`app.defaultHomePath: '/dashboard/index'`
- 接口前缀：`VITE_GLOB_API_URL=/api/v1`；全部接口经 `/api/v1` 下发
- 响应约定：`{code, message, data}`，`code === 0` 成功（Vben `defaultResponseInterceptor` 默认配置）
- HTTP 401 触发自动刷新（`POST /auth/refresh` 返回纯字符串 token）；403 无权限
- 认证接口与后端对应：

| 前端函数 | 方法/路径 | 后端返回 |
|---|---|---|
| `loginApi` | `POST /auth/login` | `{ code, message, data: { accessToken } }` |
| `refreshTokenApi` | `POST /auth/refresh` | 纯字符串新 access token（不包装） |
| `logoutApi` | `POST /auth/logout` | `{ code, message, data: null }` |
| `getAccessCodesApi` | `GET /auth/codes` | `{ code, message, data: string[] }` |
| `getUserInfoApi` | `GET /user/info` | `{ code, message, data: UserInfo }` |
| `getAllMenusApi` | `GET /menu/all` | `{ code, message, data: RouteRecordStringComponent[] }` |

- 菜单 `component` 路径规则：`/<module>/<page>/index` → 对应 `src/views/<module>/<page>/index.vue`（Vben 归一化后映射）
- 按钮权限：`v-access:code="'system:user:create'"`
- 新增页面步骤见 [扩展指南](./extension.md#新增前端页面)

## 开发命令

```bash
cd web
pnpm install
pnpm dev:ele       # 开发（:5777）
pnpm check:type    # 类型检查
pnpm build:ele     # 构建 web-ele
```
