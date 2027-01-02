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
| `cl_user_role` | 用户-角色关联 | `id`, `user_id`, `role_id`, `created_at`（uk: user_id+role_id） |
| `cl_menu` | 菜单/按钮 | `id`, `parent_id`, `type`(`catalog`/`menu`/`button`), `name`(uk), `path`, `component`, `redirect`, `icon`, `order_no`, `permission`, `status`, `hidden`, `keep_alive`, `affix_tab`, `forbidden_visible`, `created_at`, `updated_at` |
| `cl_role_menu` | 角色-菜单关联 | `id`, `role_id`, `menu_id`, `created_at`（uk: role_id+menu_id） |
| `cl_api` | API 权限记录 | `id`, `name`, `method`, `path`, `group`, `remark`, `created_at`, `updated_at`（uk: method+path） |
| `cl_role_api` | 角色-API 关联 | `id`, `role_id`, `api_id`, `created_at`（uk: role_id+api_id） |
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

## DDL 与 db:init 实现

- DDL 路径：`server/manifest/sql/{mysql,sqlite}.sql`；`server/manifest/sql/embed.go` 的 `sqlfs` 包用 `go:embed` 嵌入两份文件，仅支持 `mysql` / `sqlite`。
- `db:init` 按 `database.default.link` 前缀识别驱动 → 逐条执行对应 DDL → 再执行 `seed.Run(ctx)`；`CREATE TABLE IF NOT EXISTS` 与幂等种子保证可重复执行。
- MySQL DDL 自动提交，失败时无法整体回滚；任一步失败则命令非零退出，修复后可幂等重跑。
- `cl_api.group` 是 MySQL 保留字：MySQL DDL 用反引号、SQLite DDL 用双引号；两份 DDL 的表、字段、唯一约束、索引保持语义一致。

## 初始化与种子

- `cd server && go run main.go db:init`：执行对应驱动的 DDL，再按序执行 `internal/bootstrap/seed` 的模块种子（幂等，可重复执行）
- 种子用 Go 实现：`internal/bootstrap/seed/seed.go` 的 `All` 为有序清单 `[]seed.Module{{Name, Seed}}`，模块文件导出 `Seed<Module>(ctx)`（如同一包内的 `SeedSystem`）并登记到 `All`；当前顺序为 `system` → `example`
- `system`（`seed_system.go`）：3 个内置角色（`super_admin`、`admin`、`user`）、37 个菜单节点（10 个目录/页面 + 27 个按钮权限码，与 `docs/permissions.md` 双向一致）、2 个字典类型 `article_category`/`common_status` 共 5 条字典数据、默认管理员 `admin / 123456`（bcrypt）及角色菜单绑定；`super_admin`/`admin` 绑定全部菜单，`user` 绑定 Dashboard 与示例文章只读节点
- `example`（`seed_example.go`）：3 篇示例文章（`tech`/`product`/`essay`，`status=1`，作者 `Clavis`），按 `title` 查询时使用 `Unscoped()` 包含软删除行，已存在（含已软删除）即跳过，不重复插入
- 所有 seed 按唯一键判重、幂等，禁止依赖固定自增 ID，所有写入在同一事务内；多表关联（菜单父子、角色绑定）按 `name`/`code` 查询真实 ID
- `cl_api` 记录不通过 `db:init` 预置：首次启动（`app.syncApiOnStart: true`）或调用 `POST /api/v1/system/apis/sync` 时由接口同步补齐，并幂等调用 `seed.EnsureDefaultRoleAPIBindings` 为内置角色写入默认 API 绑定（详见 `docs/permissions.md`）

## 变更表结构

1. 同时修改 `manifest/sql/mysql.sql` 与 `manifest/sql/sqlite.sql`（`CREATE TABLE IF NOT EXISTS`，保持字段/索引一致）
2. 开发期生成流程：`cd server && go run main.go db:init && gf gen dao`（`hack/config.yaml` 指向本地 SQLite），生成文件不手改
3. 更新本文件；执行 `go run main.go db:init` 验证幂等
