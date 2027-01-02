# 权限模型与权限码

## RBAC 模型

- 用户 ──(多对多)── 角色 ──(多对多)── 菜单（含按钮）与 API
- 内置超级管理员角色 `super_admin`：绕过权限判定，不可删除、不可改 `code`，内置管理员账号不可移除该角色
- 接口权限：按 `(HTTP method, 路由模板)` 匹配 `cl_api`，取用户所有角色绑定的 API 集合，命中放行；未绑定任何 API 的路径只要求已登录；未命中返回 `40300`（HTTP 403）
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
| `super_admin` | 超级管理员 | 内置，绕过全部权限校验；种子绑定全部菜单与按钮 |
| `admin` | 管理员 | 种子绑定全部菜单与按钮（默认拥有系统管理与示例模块权限） |
| `user` | 普通用户 | 种子仅绑定 Dashboard（Dashboard、DashboardHome）与示例文章只读（Example、ExampleArticle、ExampleArticleList，权限 `example:article:list`） |

种子管理员：`admin / 123456`（首次登录后修改）。
