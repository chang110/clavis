# 扩展指南

> 约定：新增能力时，代码放到约定目录、在唯一登记处登记，其余链路（路由、权限、菜单、API 记录）由框架自动贯通。

## 扩展点地图

| 我想做… | 新增/修改位置 | 需要登记/配置 | 必须同步的文档 |
|---|---|---|---|
| 已有模块新增接口 | `server/api/<module>/v1/*.go`、`internal/controller/<module>/`、`internal/logic/<module>/` | 不改 `router.go`（`group.Bind` 自动注册）；新权限码改 `seed_<module>.go` | `docs/permissions.md`（若新增权限码）、`CHANGELOG.md` |
| 新增后端模块 | 见「新增后端模块」10 步 | `internal/cmd/router.go` 的 `group.Bind` 加一行；`internal/bootstrap/seed/seed.go` 的 `All` 加一行 | `docs/database.md`、`docs/permissions.md`、`README.md`、`CHANGELOG.md` |
| 新增数据表 | `server/manifest/sql/{mysql,sqlite}.sql` 两份 | `gf gen dao` | `docs/database.md` |
| 新增前端页面 | `web/apps/web-ele/src/views/<module>/<page>/index.vue` | 后台「菜单管理」配 `component: /<module>/<page>/index`，或模块 seed | `docs/frontend.md`（仅约定变化时） |
| 新增前端 API 调用 | `web/apps/web-ele/src/api/<module>/<entity>.ts` | — | — |
| 新增权限码 | 模块 seed 的按钮节点 `permission` | 角色管理绑定 | `docs/permissions.md`（CI 校验） |
| 新增配置项 | `server/manifest/config/config.yaml` + 读取处 | `server/.env.example` | `docs/configuration.md` |
| 新增错误码 | `server/internal/consts/code.go` | — | `docs/architecture.md` |
| 新增中间件 | `server/internal/middleware/` | `internal/cmd/router.go`：CORS/RequestLog/Response 用 `s.Use` 全局挂载，Auth/Permission 挂 `/api/v1` 分组 | `docs/architecture.md` |
| 只加菜单（不改代码） | 后台「系统管理 → 菜单管理」 | — | — |

## 新增一个 API（已有模块）

示例：用户模块加「批量禁用」`POST /api/v1/system/users/batch-disable`。

1. `server/api/system/v1/user.go` 增加 Req/Res（`g.Meta` 的 path **不写** `/api/v1` 前缀，入参用 `v:` 校验）
2. `cd server && gf gen ctrl`，在 `internal/controller/system/` 实现方法，转发到 `service.User()` 对应方法
3. 在 `internal/logic/user/` 实现业务，`gf gen service` 更新 `internal/service`
4. 权限码：优先复用已有（如 `system:user:update`）；确需新增则在 `internal/bootstrap/seed/seed_system.go` 增加按钮节点与 `permission`
5. API 记录：无需手工处理（阶段 3 接入后，启动时 `app.syncApiOnStart` 自动补齐，或 `POST /api/v1/system/apis/sync`）
6. 后台「角色管理」给角色授权（分配 API / 菜单）
7. 补测试（正常 + 权限/校验异常路径）
8. 更新 `docs/permissions.md`（新增权限码时）、`docs/architecture.md`（新增错误码时）、`CHANGELOG.md`

## 新增后端模块（以 example 为范本）

1. 两份 DDL 同步加表（`CREATE TABLE IF NOT EXISTS`，字段 `snake_case`，含 `created_at` / `updated_at`，软删除加 `deleted_at`）
2. `cd server && gf gen dao` 生成 `dao` / `entity` / `do`
3. `server/api/<module>/v1/<entity>.go` 定义接口
4. `gf gen ctrl` 生成骨架并在 `internal/controller/<module>/` 实现，模块导出 `NewV1()`
5. `internal/logic/<name>/<name>.go` 实现业务（一级目录，如 `internal/logic/user/`、`internal/logic/example/`；`gf gen service` 只扫描 `internal/logic` 的直接子目录，不要再嵌套层级），`gf gen service`
6. `internal/cmd/router.go` 的 `group.Bind(...)` 加一行（**唯一手工登记点**）
7. 新建 `internal/bootstrap/seed/seed_<module>.go`，导出 `Seed<Module>(ctx)`（如 `SeedSystem`），写菜单/按钮权限/字典；在 `internal/bootstrap/seed/seed.go` 的 `All` 有序清单（`[]seed.Module{{Name, Seed}}`）登记
8. 补测试（logic 单测 + 集成用例）
9. 前端页面：`views/<module>/<entity>/index.vue` + `api/<module>/<entity>.ts`；菜单 `component` = `/<module>/<entity>/index`
10. 更新 `docs/database.md`、`docs/permissions.md`、`README.md` 功能清单、`CHANGELOG.md`

### router.go 结构（全站唯一路由/中间件注册处）

```go
s.Use(
    middleware.CORS(cfg.CORS.AllowOrigins),
    middleware.RequestLog(),
    middleware.Response(),
)
s.Group("/api/v1", func(group *ghttp.RouterGroup) {
    group.Middleware(
        middleware.Auth(tokens),
        middleware.Permission(),
    )
    group.Bind(
        auth.NewV1(),
        system.NewV1(),
        example.NewV1(),
        // 新增模块：在此加一行
    )
})
```

- 中间件均为工厂函数，返回 `ghttp.HandlerFunc`；CORS/RequestLog/Response 必须全局挂载（覆盖未匹配路由、方法不允许与 panic 的统一响应），Auth/Permission 只挂在 `/api/v1` 分组
- `RequestLog` 位于 `Response` 外层以记录最终 HTTP 状态码；5xx 对外只返回通用文案，完整错误写日志
- 阶段 2 尚无业务模块，`group.Bind` 留待阶段 3 接入 `auth`/`system`/`example`

## 新增前端页面

1. 页面：`web/apps/web-ele/src/views/<module>/<page>/index.vue`
2. API：`web/apps/web-ele/src/api/<module>/<page>.ts`（类型用 `namespace`）
3. 菜单：后台菜单管理新增（类型 `menu`，`component` = `/<module>/<page>/index`，`name` 唯一），或在模块 seed 声明
4. 按钮权限：`v-access:code="'<module>:<page>:create'"`（权限码须先在菜单/按钮节点定义）
5. 无需改前端路由：`router/access.ts` 通过 `import.meta.glob('../views/**/*.vue')` 自动收录，路由由 `/menu/all` 下发

## 扩展自检清单

- [ ] 四件套齐全：`api`、`controller`、`logic`、`service`（数据表另有 `dao`/`entity`/`do`）
- [ ] 新模块已在 `internal/cmd/router.go` 登记；新 API 无需改 router
- [ ] 菜单/按钮权限已在 `seed_<module>.go` 定义（导出 `Seed<Module>(ctx)`）；新 seed 文件已在 `seed.go` 的 `All` 登记
- [ ] `cl_api` 可由启动同步 / `POST /api/v1/system/apis/sync` 自动补齐（阶段 3 接入，不手工维护 API 种子）
- [ ] 两份 DDL 同步修改且幂等
- [ ] `docs/permissions.md` 与 seed 中的权限码一致（CI `docs-check`）
- [ ] 新增逻辑有测试
- [ ] 关键文件已写/更新文件头「约定」注释
- [ ] `CHANGELOG.md` 的 `Unreleased` 段已更新

## 单一事实来源

| 信息 | 唯一来源 | 派生/自动同步 |
|---|---|---|
| 路由与中间件 | `internal/cmd/router.go` | API 记录自动同步到 `cl_api`（阶段 3 接入） |
| 菜单与权限码初始值 | `internal/bootstrap/seed/seed_<module>.go` | `db:init` 写入；`/auth/codes` 实时计算 |
| 表结构 | `manifest/sql/{mysql,sqlite}.sql` | `gf gen dao` 生成 `dao/entity/do` |
| 权限码文档 | `docs/permissions.md` | CI 校验与 seed 一致 |
| 配置项 | `manifest/config/config.yaml` | `docs/configuration.md`、`server/.env.example` |
| 接口文档 | 代码 `g.Meta` 注解 | 自动生成 `/api.json`、`/swagger` |
