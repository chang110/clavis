# 权限模型与权限码

## RBAC 模型

- 用户 ──(多对多)── 角色 ──(多对多)── 菜单（含按钮）与 API
- 三个内置角色（`super_admin`、`admin`、`user`）均不可删除、不可修改 `code`，且 `super_admin` 不可禁用；`super_admin` 绕过权限判定（基于实时状态），内置管理员账号 `admin` 不可删除、不可禁用，也不可移除其 `super_admin` 角色
- 实时授权：每次受保护请求由 Auth 中间件实时校验 `cl_user`（未软删且 `status=1`）并从 `cl_user_role` JOIN `cl_role(status=1)` 加载启用角色；access token 的 `roles` claims 不作为授权依据，禁用/软删用户或角色变更立即生效
- 接口权限：按 `(HTTP method, 路由模板)` 匹配 `cl_api`，取实时启用角色绑定的 API 集合，命中放行；未登记 `cl_api` 的受保护接口默认拒绝（fail-closed，`40300`），仅 `loginOnlyRoutes` 白名单与 `super_admin` 例外；未命中返回 `40300`（HTTP 403）。`super_admin` 直接放行
- 登录即可白名单 `loginOnlyRoutes`（`internal/middleware/permission.go`，精确匹配 method + 完整路由模板）：`GET /api/v1/auth/codes`、`GET /api/v1/user/info`、`PUT /api/v1/user/profile`、`PUT /api/v1/user/password`、`GET /api/v1/menu/all`、`GET /api/v1/system/stats`、`GET /api/v1/system/dicts/{typeCode}`；未列入白名单且未登记 `cl_api` 的受保护接口默认返回 `40300`
- 登出接口 `POST /api/v1/auth/logout` 为公开接口（不在 `loginOnlyRoutes` 中）：携带 refresh Cookie 即可撤销 refresh 并清除 Cookie，可解析的 access token 一并吊销；因此 access token 失效时仍能完成服务端清理
- 按钮权限：`GET /auth/codes` 返回当前用户所有菜单节点的 `permission`（去重），前端用 `v-access:code` 控制按钮显示

## 权限码规范

- 格式：`模块:资源:动作`（如 `system:user:create`）
- 动作词表：`list`、`create`、`update`、`delete`，自定义动作需在本文件登记
- 权限码只定义在菜单/按钮节点（`cl_menu.permission`），种子写在 `server/internal/bootstrap/seed/seed_<module>.go`
- **本文件必须列出完整权限码（不要用 `a\|b` 简写）**，CI 会校验本文件与 seed 中权限码一致

## 权限码清单

> 以下 27 个权限码由 `server/internal/bootstrap/seed/seed_system.go` 的菜单/按钮种子写入；`GET /auth/codes` 返回当前用户所有角色绑定菜单节点中非空 `permission` 的去重集合，与清单一致。

### 系统管理

| 权限码 | 说明 |
|---|---|
| `system:user:list` | 用户列表/详情 |
| `system:user:create` | 新增用户 |
| `system:user:update` | 更新用户、启用/禁用 |
| `system:user:delete` | 删除用户 |
| `system:user:reset-password` | 重置用户密码 |
| `system:role:list` | 角色列表/详情 |
| `system:role:create` | 新增角色 |
| `system:role:update` | 更新角色 |
| `system:role:delete` | 删除角色 |
| `system:role:assign` | 分配菜单与 API 权限 |
| `system:menu:list` | 菜单树/详情 |
| `system:menu:create` | 新增菜单 |
| `system:menu:update` | 更新菜单 |
| `system:menu:delete` | 删除菜单 |
| `system:api:list` | API 列表 |
| `system:api:create` | 新增 API |
| `system:api:update` | 更新 API |
| `system:api:delete` | 删除 API |
| `system:api:sync` | 从路由同步 API |
| `system:dict:list` | 字典类型/数据查询 |
| `system:dict:create` | 新增字典 |
| `system:dict:update` | 更新字典 |
| `system:dict:delete` | 删除字典 |

### 示例模块

| 权限码 | 说明 |
|---|---|
| `example:article:list` | 文章列表/详情 |
| `example:article:create` | 新增文章 |
| `example:article:update` | 更新文章 |
| `example:article:delete` | 删除文章 |

## 内置角色与种子账号

| 角色 code | 名称 | 说明 |
|---|---|---|
| `super_admin` | 超级管理员 | 内置，不可删除/不可禁用/不可改 code，绕过全部权限校验；种子绑定全部菜单与按钮 |
| `admin` | 管理员 | 内置，不可删除/不可改 code；种子绑定全部菜单与按钮（默认拥有系统管理与示例模块权限）；接口同步时默认绑定全部 `cl_api` |
| `user` | 普通用户 | 内置，不可删除/不可改 code；种子仅绑定 Dashboard（Dashboard、DashboardHome）与示例文章只读（Example、ExampleArticle、ExampleArticleList，权限 `example:article:list`）；接口同步时默认绑定 8 条登录/只读 API |

种子管理员：`admin / 123456`（首次登录后修改）；该账号不可删除、不可禁用，且必须保留 `super_admin` 角色绑定。

实时授权：每个受保护请求由 Auth 中间件实时校验 `cl_user`（未软删且 `status=1`）并加载启用角色；用户禁用/软删后旧 access token 立即返回 40100，角色绑定或角色状态变更立即按新角色判权，`super_admin` 绕过同样要求用户实时启用；`super_admin` 角色不可禁用，内置管理员账号 `admin` 不可禁用。

## API 同步与默认绑定

- 启动时（`app.syncApiOnStart: true`，由 `apiSyncPlugin` 在路由绑定后、监听前执行）或 `POST /api/v1/system/apis/sync` 会扫描已注册路由，向 `cl_api` 补齐缺失的 `(method, path)` 记录（幂等、只增不删，不删除手工维护记录）；未发现业务路由或同步失败会阻止启动。
- 同步完成后 `seed.EnsureDefaultRoleAPIBindings` 幂等补齐默认绑定：`admin` 角色绑定全部 `cl_api`，`user` 角色精确绑定 8 条：
  - `GET /api/v1/auth/codes`
  - `POST /api/v1/auth/logout`
  - `GET /api/v1/user/info`
  - `GET /api/v1/menu/all`
  - `GET /api/v1/system/stats`
  - `GET /api/v1/system/dicts/{typeCode}`
  - `GET /api/v1/example/articles`
  - `GET /api/v1/example/articles/{id}`
- 尚未注册的路由在默认绑定中跳过；绑定关系按 `(role_id, api_id)` 判重，重复同步幂等。`super_admin` 绕过权限判定，无需 API 绑定；新角色由管理员在角色管理中分配 API。未登记 `cl_api` 的受保护接口默认返回 `40300`（fail-closed），仅 `loginOnlyRoutes` 白名单与 `super_admin` 例外，因此关闭启动同步时须先手动同步并绑定角色再开放接口。
- `GET /auth/codes`：`super_admin` 返回全部启用菜单的非空 `permission`；其余用户返回所有启用角色绑定的启用菜单节点的非空 `permission`，去重排序。
