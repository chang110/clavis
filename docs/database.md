# 数据库设计

- 表统一前缀 `cl_`；DDL 在 `server/manifest/sql/{mysql,sqlite}.sql`（两份必须同步）
- SQLite 用于本地开箱与测试；MySQL 8 用于生产
- 所有查询走 GoFrame ORM，不写方言 SQL
- 状态字段：`status`（1 启用 / 0 禁用）

## 表清单

| 表 | 用途 | 关键字段 |
|---|---|---|
| `cl_user` | 用户 | `id`, `username`(uk), `password`(bcrypt), `nickname`, `avatar`, `email`, `phone`, `status`, `remark`, `created_at`, `updated_at`, `deleted_at` |
| `cl_role` | 角色 | `id`, `code`(uk), `name`, `sort`, `status`, `remark`, `created_at`, `updated_at` |
| `cl_user_role` | 用户-角色关联 | `id`, `user_id`, `role_id`（uk: user_id+role_id） |
| `cl_menu` | 菜单/按钮 | `id`, `parent_id`, `type`(`catalog`/`menu`/`button`), `name`(uk), `path`, `component`, `redirect`, `icon`, `order_no`, `permission`, `status`, `hidden`, `keep_alive`, `affix_tab`, `forbidden_visible`, `created_at`, `updated_at` |
| `cl_role_menu` | 角色-菜单关联 | `id`, `role_id`, `menu_id`（uk: role_id+menu_id） |
| `cl_api` | API 权限记录 | `id`, `name`, `method`, `path`, `group`, `remark`, `created_at`, `updated_at`（uk: method+path） |
| `cl_role_api` | 角色-API 关联 | `id`, `role_id`, `api_id`（uk: role_id+api_id） |
| `cl_dict_type` | 字典类型 | `id`, `code`(uk), `name`, `status`, `remark`, `created_at`, `updated_at` |
| `cl_dict_data` | 字典数据 | `id`, `type_code`, `label`, `value`, `sort`, `status`, `remark`, `created_at`, `updated_at`（uk: type_code+value） |
| `cl_example_article` | 示例文章 | `id`, `title`, `category`, `status`, `author`, `content`, `created_at`, `updated_at`, `deleted_at` |

## 关系

```mermaid
erDiagram
  cl_user ||--o{ cl_user_role : has
  cl_role ||--o{ cl_user_role : assigned
  cl_role ||--o{ cl_role_menu : has
  cl_menu ||--o{ cl_role_menu : granted
  cl_role ||--o{ cl_role_api : has
  cl_api ||--o{ cl_role_api : granted
  cl_dict_type ||--o{ cl_dict_data : contains
```

## 初始化与种子

- `cd server && go run main.go db:init`：执行对应驱动的 DDL，再按序执行 `internal/bootstrap/seed` 的模块种子（幂等，可重复执行）
- 种子内容见设计文档 §4.8；种子用 Go 实现，新增模块在 `seed_<module>.go` 中定义并在 `seed.go` 的 `All` 中登记

## 变更表结构

1. 同时修改 `manifest/sql/mysql.sql` 与 `manifest/sql/sqlite.sql`（`CREATE TABLE IF NOT EXISTS`，保持字段/索引一致）
2. `cd server && gf gen dao` 重新生成 `internal/dao`、`internal/model/entity`、`internal/model/do`
3. 更新本文件；执行 `go run main.go db:init` 验证幂等
