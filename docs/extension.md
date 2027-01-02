# 扩展指南

> 约定：新增能力时，代码放到约定目录、在唯一登记处登记，其余链路（路由、权限、菜单、API 记录）由框架自动贯通。

## 扩展点地图

| 我想做… | 新增/修改位置 | 需要登记/配置 | 必须同步的文档 |
|---|---|---|---|
| 已有模块新增接口 | `server/api/<module>/v1/*.go`、`internal/controller/<module>/`、`internal/logic/<module>/` | 不改 `router.go`（`group.Bind` 自动注册）；新权限码改 `seed_<module>.go` | `docs/permissions.md`（若新增权限码）、`CHANGELOG.md` |
| 新增后端模块 | 见「新增后端模块」10 步 | `internal/cmd/router.go` 的 `group.Bind` 加一行；`internal/bootstrap/seed/seed.go` 的 `All` 加一行 | `docs/database.md`、`docs/permissions.md`、`README.md`、`CHANGELOG.md` |
| 新增数据表 | `server/manifest/sql/{mysql,sqlite}.sql` 两份 | `gf gen dao` | `docs/database.md` |
| 新增前端页面 | `web/apps/web-ele/src/views/<module>/<page>/index.vue`（写「约定」头） | 后台「菜单管理」配 `component: /<module>/<page>/index`，或模块 seed | `docs/frontend.md`（仅约定变化时） |
| 新增前端 API 调用 | `web/apps/web-ele/src/api/<module>/<entity>.ts`（写「约定」头） | — | — |
| 新增权限码 | 模块 seed 的按钮节点 `permission` | 角色管理绑定 | `docs/permissions.md`（CI 校验） |
| 新增配置项 | `server/manifest/config/config.yaml` + 读取处 | `server/.env.example` | `docs/configuration.md` |
| 新增错误码 | `server/internal/consts/code.go` | — | `docs/architecture.md` |
| 新增中间件 | `server/internal/middleware/` | `internal/cmd/router.go`：CORS/RequestLog/Response 用 `s.Use` 全局挂载，Auth/Permission 挂 `/api/v1` 分组 | `docs/architecture.md` |
| 只加菜单（不改代码） | 后台「系统管理 → 菜单管理」 | — | — |

## 新增一个 API（已有模块）

示例：用户模块加「批量禁用」`POST /api/v1/system/users/batch-disable`。

1. `server/api/system/v1/user.go` 增加 Req/Res（`g.Meta` 的 path **不写** `/api/v1` 前缀，如 `path:"/system/users/batch-disable" method:"post"`；入参用 `v:` 标签校验）
2. `cd server && gf gen ctrl -m -y` 更新接口与 controller 骨架；在 `internal/controller/system/` 实现方法，只转发 `service.User()` 对应方法
3. 在 `internal/logic/user/` 实现业务，执行 `gf gen service` 更新 `internal/service`（生成文件不手改）；返回值/入参结构放 `internal/model`
4. 权限码：优先复用已有（如 `system:user:update`）；确需新增则在 `internal/bootstrap/seed/seed_system.go` 增加按钮节点与 `permission`
5. API 记录：无需手工处理；启动时 `app.syncApiOnStart: true` 自动补齐缺失路由，或调用 `POST /api/v1/system/apis/sync`（只增不删、幂等，并补齐默认角色绑定）
6. 后台「角色管理」给角色授权（分配 API / 菜单）；未登记 `cl_api` 的受保护接口默认拒绝（40300，fail-closed），需先同步/登记 API 并绑定角色；真正登录即可的接口才在 `internal/middleware/permission.go` 的 `loginOnlyRoutes` 登记
7. 补测试（正常 + 校验/权限/不存在等异常路径）；参考 `server/internal/cmd/example_integration_test.go`、`system_dict_stats_test.go`
8. 更新 `docs/permissions.md`（新增权限码时）、`docs/architecture.md`（新增错误码/白名单时）、`CHANGELOG.md`

## 新增后端模块（以 example 为范本）

`example` 模块是后端与前端都完整的参照：后端 `server/api/example/v1/article.go` → `internal/controller/example/` → `internal/logic/example/article.go` → `internal/service/example.go`，种子在 `internal/bootstrap/seed/seed_example.go`，端到端测试在 `server/internal/cmd/example_integration_test.go`；前端页在 `web/apps/web-ele/src/views/example/article/index.vue`，API 在 `web/apps/web-ele/src/api/example/article.ts`。

1. **表结构**：`server/manifest/sql/{mysql,sqlite}.sql` 同步加表（`CREATE TABLE IF NOT EXISTS`，字段 `snake_case`，主键/唯一键/索引显式命名，含 `created_at` / `updated_at`，软删除加 `deleted_at`）；两份 DDL 位置和列定义保持一致
2. **生成数据层**：`cd server && gf gen dao` 生成 `internal/dao`、`internal/model/entity`、`internal/model/do`（生成文件不手改）；`entity.ClExampleArticle` 等字段以实际生成结果为准
3. **定义 API**：`server/api/example/v1/article.go` 写 Req/Res 与 `g.Meta`（完整相对路径、`method`、`tags`、`summary`，`Id` 用 `in:path`，列表分页用 `query`）；响应结构引用 `internal/model` 的 DTO（如 `model.ArticleItem`、`model.ArticleListResult`、`model.Empty`），DTO 在 `server/internal/model/article.go` 手写
4. **生成接口与 controller 骨架**：`cd server && gf gen ctrl -m -y` 生成 `api/example/example.go`（接口 `IExampleV1`）与 `internal/controller/example/{example.go,example_new.go,example_v1_article.go}`；手写的 controller 文件前 40 行补「约定」头，方法只做转发：

```go
func (c *ControllerV1) ArticleList(ctx context.Context, req *v1.ArticleListReq) (res *v1.ArticleListRes, err error) {
	return service.Article().List(ctx, req)
}
```

5. **实现业务与注册 service**：新建 `internal/logic/example/article.go`（目录必须直接位于 `internal/logic` 下，不要再嵌套层级），写「约定」头，接收者命名为 `sArticle`，`init()` 中调用 `service.RegisterArticle(New())`；执行 `cd server && gf gen service` 生成 `internal/service/example.go`（`IArticle` 接口、`Article()` 访问器、`RegisterArticle()`）并维护 `internal/logic/logic.go`（空白导入所有 logic 包，不要手改）
6. **登记路由**：`internal/cmd/router.go` 的 `group.Bind(...)` 加一行 `examplectl.NewV1()`（**全站唯一手工登记点**）；`router.go` 空白导入 `github.com/chang110/clavis/internal/logic`，确保 `init` 注册被执行。`g.Meta.path` 相对 `/api/v1`，不写 `/api/v1` 前缀
7. **种子**：新建 `internal/bootstrap/seed/seed_<module>.go`，导出 `Seed<Module>(ctx)`（如 `SeedExample`），写菜单/按钮权限/字典/示例数据；在 `internal/bootstrap/seed/seed.go` 的 `All` 有序清单（`[]seed.Module{{Name, Seed}}`）登记，依赖顺序由 `All` 顺序保证；种子必须幂等，唯一性判重考虑软删除行（如示例文章按 `title` + `Unscoped()` 判重）
8. **测试**：补集成/逻辑测试；HTTP 集成测试复用 `server/internal/cmd` 中的 `startProductionTestServer`、`mustLogin`、`doSystemRequest` 等辅助，覆盖正常、参数校验、404/403、权限码与种子幂等
9. **前端页面**：按现状新增页面与 API，并以 `system/user`、`example/article` 为范本：
   - 页面目录 `web/apps/web-ele/src/views/<module>/<entity>/`：`index.vue`（`Page` + `useVbenVxeGrid` + 抽屉挂载与联动逻辑，文件前 40 行写「约定」头，`defineOptions({ name: '<Module><Entity>' })`）、`data.ts`（搜索/表单 schema 与列定义，操作列按权限码控制显示）、`modules/*.vue`（`useVbenDrawer` + `useVbenForm` 抽屉表单）；按钮权限用 `v-access:code`
   - API `web/apps/web-ele/src/api/<module>/<entity>.ts`，文件前 40 行写「约定」头，类型放文件内 `namespace`（如 `api/system/user.ts`、`api/example/article.ts`）
   - 菜单在后台「菜单管理」新增（类型 `menu`，`component` = `/<module>/<entity>/index`，`name` 唯一），或由模块 seed 写入；前端路由由 `/menu/all` 动态下发，`router/access.ts` 通过 `import.meta.glob('../views/**/*.vue')` 自动收录视图，无需手改前端路由表
   - 修改后执行 `cd web && npx -y pnpm@10.33.4 check:type && npx -y pnpm@10.33.4 build:ele`，涉及权限码时同步 `docs/permissions.md`
10. **文档收口**：更新 `docs/database.md`、`docs/permissions.md`（若新增权限码）、`docs/architecture.md`（若改中间件/白名单/错误码）、`README.md` 功能清单、`CHANGELOG.md` 的 `Unreleased` 段

### 示例文件清单（example 模块）

| 文件 | 作用 | 生成/手写 |
|---|---|---|
| `server/api/example/example.go` | `IExampleV1` 接口 | `gf gen ctrl` 生成，不手改 |
| `server/api/example/v1/article.go` | Req/Res 与 `g.Meta` 路由元数据 | 手写，写「约定」头 |
| `server/internal/controller/example/example.go`、`example_new.go` | 控制器定义与 `NewV1()` | 生成骨架；补「约定」头 |
| `server/internal/controller/example/example_v1_article.go` | 方法转发到 `service.Article()` | 手写，写「约定」头 |
| `server/internal/logic/example/article.go` | 业务实现、`init` 注册 | 手写，写「约定」头 |
| `server/internal/service/example.go`、`internal/logic/logic.go` | 服务接口与注册导入 | `gf gen service` 生成，不手改 |
| `server/internal/model/article.go` | `ArticleItem`/`ArticleListResult` 等 DTO | 手写 |
| `server/internal/bootstrap/seed/seed_example.go` | 示例文章种子 | 手写，写「约定」头 |

### API 定义要点

- 路径元数据示例：`g.Meta` + `path:"/example/articles/{id}" method:"get" tags:"ExampleArticle" summary:"文章详情"`；列表 `path:"/example/articles" method:"get"`，查询参数标注 `in:"query"`，路径参数 `in:"path"`
- 中文校验消息直接写在标签中，如 `Title string json:"title" v:"required#请输入文章标题"`；`v:"required"` 对 `*int` 缺省同样生效
- 更新类接口的可选保持字段用 `*int`（nil 表示保持）；必填状态字段用 `*int` + `v:"required#请选择状态"` 并在 logic 补 nil 校验，禁止用 `int` 零值代表缺省；用户名校验在 trim 后按 rune 3–32 位判断；内置角色（super_admin/admin/user）不可删除、不可修改 code，super_admin 不可禁用；内置管理员账号 admin 不可删除/禁用且必须保留 super_admin 绑定
- 业务错误码：重复/冲突等业务错误用 `gcode.New(consts.CodeBusiness, ...)`（10000，HTTP 200）；参数/业务规则校验用 `consts.CodeInvalidParam`（40000）；资源不存在或已软删除用 `consts.CodeNotFound`（40400）；不要直接返回 GoFrame 内部错误码
- 列表统一分页 `page`（默认 1）、`pageSize`（默认 20，最大 100，`model.NormalizePage`），响应 `{list,total,page,pageSize}`；新增/更新/详情返回 `*Item`，删除/状态切换返回 `model.Empty`（data `{}`）
- 写库走 GoFrame ORM（`dao`/`g.DB()`/`g.Model()`，不写 MySQL 方言 SQL）；跨表写与种子使用 `g.DB().Transaction`；软删除写 `deleted_at`，更新/查询条件排除已软删除行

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
- Auth 校验令牌/黑名单后实时查询 `cl_user`（未软删且 `status=1`）与启用角色，Permission 使用实时角色判权而非 access token 的 `roles` claims；禁用/软删/角色变更立即生效
- 公开接口（无需登录）在 `internal/middleware/auth.go` 的 `publicRoutes` 按 method + 完整路由模板登记，当前为 `/auth/login`、`/auth/refresh`、`/auth/logout`（登出无有效 access token 也可凭 refresh Cookie 清理会话）；登录即可（不检查 `cl_api`）的接口在 `internal/middleware/permission.go` 的 `loginOnlyRoutes` 登记，当前为 `GET /auth/codes`、`GET /user/info`、`PUT /user/profile`、`PUT /user/password`、`GET /menu/all`、`GET /system/stats`、`GET /system/dicts/{typeCode}`；其余受保护接口未登记 `cl_api` 时默认返回 40300（fail-closed）
- `POST /api/v1/auth/refresh` 成功返回纯字符串新 access token（不包装 JSON），同时轮换 refresh Cookie；其余接口统一 `{code, message, data}`

## 新增前端页面

1. 页面：`web/apps/web-ele/src/views/<module>/<page>/`，`index.vue` 文件前 40 行写「约定」头（职责/该改哪里/禁止事项/相关文档），采用 Vben `Page` + `useVbenVxeGrid`（搜索/工具栏/分页）+ `useVbenDrawer` + `useVbenForm` 抽屉；搜索/表单 schema 与列定义放 `data.ts`，抽屉表单放 `modules/*.vue`；参考 `views/system/user/`（搜索/状态开关/重置密码抽屉）与 `views/example/article/`（字典选项映射）
2. API：`web/apps/web-ele/src/api/<module>/<page>.ts`，写「约定」头，类型用 `namespace`，参考 `api/system/user.ts`、`api/example/article.ts`；请求统一走 `requestClient`（自动解包 `data`），认证/刷新/登出在 `api/core/`
3. 菜单：后台菜单管理新增（类型 `menu`，`component` = `/<module>/<page>/index`，`name` 唯一），或在模块 seed 声明
4. 按钮权限：`v-access:code="'<module>:<page>:create'"`（权限码须先在菜单/按钮节点定义并同步 `docs/permissions.md`）
5. 无需改前端路由：`router/access.ts` 通过 `import.meta.glob('../views/**/*.vue')` 自动收录，路由由 `/menu/all` 下发
6. 检查：`cd web && npx -y pnpm@10.33.4 check:type && npx -y pnpm@10.33.4 build:ele`；页面清单、API 函数与偏好说明见 [前端开发指南](./frontend.md)

## 扩展自检清单

- [ ] 四件套齐全：`api`、`controller`、`logic`、`service`（数据表另有 `dao`/`entity`/`do`）
- [ ] 新模块已在 `internal/cmd/router.go` 登记；新 API 无需改 router
- [ ] 菜单/按钮权限已在 `seed_<module>.go` 定义（导出 `Seed<Module>(ctx)`）；新 seed 文件已在 `seed.go` 的 `All` 登记
- [ ] `cl_api` 可由启动同步 / `POST /api/v1/system/apis/sync` 自动补齐（不手工维护 API 种子）
- [ ] 两份 DDL 同步修改且幂等
- [ ] `docs/permissions.md` 与 seed 中的权限码一致（CI `docs-check`）
- [ ] 新增逻辑有测试
- [ ] 前端页面/API 改动已通过 `cd web && npx -y pnpm@10.33.4 check:type && npx -y pnpm@10.33.4 build:ele`
- [ ] 关键文件（`api/*/v1/*.go`、`internal/controller/*/*.go`、`internal/logic/*/*.go`、`seed_*.go` 等）已写「约定」文件头
- [ ] 生成文件（`internal/service`、`api/<module>/<module>.go`、`internal/dao`、`entity`、`do`）未手改
- [ ] `CHANGELOG.md` 的 `Unreleased` 段已更新

## 单一事实来源

| 信息 | 唯一来源 | 派生/自动同步 |
|---|---|---|
| 路由与中间件 | `internal/cmd/router.go` | API 记录自动同步到 `cl_api`，并补齐默认角色绑定 |
| 菜单与权限码初始值 | `internal/bootstrap/seed/seed_<module>.go` | `db:init` 写入；`/auth/codes` 实时计算 |
| 表结构 | `manifest/sql/{mysql,sqlite}.sql` | `gf gen dao` 生成 `dao/entity/do` |
| 权限码文档 | `docs/permissions.md` | CI 校验与 seed 一致 |
| 配置项 | `manifest/config/config.yaml` | `docs/configuration.md`、`server/.env.example` |
| 接口文档 | 代码 `g.Meta` 注解 | 自动生成 `/api.json`、`/swagger` |
