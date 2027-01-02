# 阶段 3：服务端业务模块实现计划

> **For agentic workers:** 按任务顺序内联执行（executing-plans）；每个任务先写失败测试再实现，任务完成即提交并更新任务 ledger。

**Goal:** 按设计文档 §4.3–§4.9、§7 阶段 3，完成 auth / system(user、role、menu、api、dict、stats) / example 全部服务端业务接口、RBAC 权限落地、幂等种子、真实 HTTP 集成测试与冒烟脚本，并同步文档。

**Architecture:** 沿用 GoFrame v2 的 `api/<module>/v1`（入出参 + `g.Meta` 路由）→ `internal/controller/<module>`（仅参数转换与转发）→ `internal/logic`（业务实现，`init` 注册到 `internal/service` 接口）→ `dao/entity/do`（`g.DB()`/DAO，禁止方言 SQL）。认证使用 HS256 双 token + HttpOnly refresh Cookie + jti 黑名单；权限中间件按 `(method, 路由模板)` 查 `cl_api` 与 `cl_role_api`；`super_admin` 放行，登录即可的接口使用显式白名单。

**Tech Stack:** Go 1.25、GoFrame v2.10.7、golang.org/x/crypto/bcrypt、SQLite（测试/默认）与 MySQL 8 双 DDL、`gf gen service` / `gf gen ctrl`、bash + curl 冒烟脚本。

**Spec:** `docs/superpowers/specs/2027-01-01-clavis-design.md` §4.3–§4.9、§6.1、§6.4、§7、§11；前置计划 `2027-01-01-01-repo-skeleton.md`、`2027-01-01-02-server-foundation.md`。

**Global Constraints:**
- 仓库不得出现其他开源 admin 框架的名称、标识、命名或文案；只用 Clavis 体系。
- 文档与代码同提交：本计划相关任务同步更新 `docs/extension.md`、`docs/backend.md`、`docs/permissions.md`、`docs/database.md`、`docs/configuration.md`、`docs/architecture.md`、`docs/development.md`、`CHANGELOG.md`（`Unreleased` 段）。
- 路由与中间件只在 `server/internal/cmd/router.go` 注册；菜单与权限码只写在 `server/internal/bootstrap/seed/seed_<module>.go`（`seed_system.go` 必须精确包含 27 个权限码，`node scripts/check-docs.mjs` 会双向比对）。
- 生成文件（`internal/dao`、`internal/model/entity`、`internal/model/do`、`internal/service`）不手改；`gf gen ctrl -m` 生成的 controller 骨架可补实现，但所有 `api/*/v1/*.go`、`internal/controller/*/*.go`、`internal/logic/*/*.go`、`seed_*.go` 非测试文件前 40 行必须有「约定」注释。
- SQL 一律走 GoFrame ORM，不写 MySQL 方言；表前缀 `cl_`；DDL 不在本阶段修改，如需改必须两份同步并同步文档。
- 响应 `{code, message, data}`：`0` 成功；输入/引用非法用 `gcode.CodeInvalidParameter`（归一化 40000，HTTP 400）；目标资源不存在用 `gcode.CodeNotFound`（40400，HTTP 404）；业务冲突/守卫用 `consts.CodeBusiness`（10000，HTTP 200，保留中文文案）；未认证 40100/HTTP 401；无权限 40300/HTTP 403；内部错误 50000/HTTP 500。
- 列表统一 `page`（默认 1、<1 按 1）、`pageSize`（默认 20、<1 按 20、>100 按 100），响应 `{list,total,page,pageSize}`；分页参数在逻辑层归一化（`model.NormalizePage`），不因超限报校验错误。
- 每次提交前在 `server/` 执行 `gofmt -l .`（应无输出）、`go vet ./...`、`go test ./... -count=1`、`go build ./...`；仓库根执行 `node scripts/check-docs.mjs`、`make license-check`。工具命令：`export PATH=/usr/local/go/bin:/root/go/bin:$PATH`（WSL 内）；复杂 shell 请写成 `server/tmp/*.sh`（已忽略）再执行，避免引号/转义问题。
- 测试使用真实 HTTP + 临时 SQLite（现有 `internal/cmd/TestMain` 已配置临时库并执行 `dbinit.Run`）。每个任务先提交测试（RED），再实现（GREEN）；测试间通过唯一后缀/查询结果断言，不依赖固定自增 ID 或执行顺序。

**Review Focus:**
- 认证与权限：refresh 轮换与旧令牌吊销、Cookie 属性、登出同时吊销 refresh/access、登录即可白名单是否只放行白名单内 method+路由模板、未登记 API 默认拒绝（fail-closed）、已登记 API 无权限 403、`super_admin` 放行且受保护。
- 数据一致性：写操作使用事务（用户角色绑定、角色分配、菜单/角色/API 关联清理、字典类型级联、文章软删除），幂等种子与重复执行 `db:init` 不产生重复数据、不依赖固定 ID。
- 安全：任何响应不得返回密码哈希；创建/重置密码使用 bcrypt cost 10、6–64 个字符且 UTF-8 编码不超过 72 字节（超限返回 40000）；更新用户不可改 username/password；不能删除自己、内置 admin、super_admin 角色，不能改 super_admin code，不能移除 admin 的 super_admin 绑定。
- 错误与契约：所有响应符合 `{code,message,data}`；refresh 成功为纯字符串、失败走统一 401 JSON；参数校验/唯一冲突/资源不存在/内部错误状态码与文案正确。

---

## 公共接口契约（各任务共同遵守）

### 路由与权限白名单

| 模块 | Method + 路径（均带 `/api/v1` 前缀） | 权限码（cl_api 绑定后校验） | 备注 |
|---|---|---|---|
| auth | `POST /auth/login` | 免登录（Auth 白名单） | 返回 `{accessToken}` + Set-Cookie `clavis_refresh_token` |
| auth | `POST /auth/refresh` | 免登录（Auth 白名单） | 读 Cookie，轮换令牌，成功纯字符串、失败 401 |
| auth | `GET /auth/codes` | 登录即可（Permission loginOnly） | 用户权限码 |
| auth | `POST /auth/logout` | 免登录（Auth 白名单，凭 refresh Cookie 撤销） | 清 Cookie + 吊销；access token 失效时仍可登出 |
| auth | `GET /user/info`、`GET /menu/all` | 登录即可 | info / Vben 路由树 |
| system | `GET /system/stats` | 登录即可 | 五表计数 |
| system | `GET /system/dicts/{typeCode}` | 登录即可 | 启用字典数据 |
| system | `GET/POST /system/users`、`GET/PUT/DELETE /system/users/{id}`、`PUT /system/users/{id}/password`、`PUT /system/users/{id}/status` | `system:user:list/create/update/delete/reset-password` | 删除软删除；不可删自己/admin；admin 必须保留 super_admin |
| system | `GET/POST /system/roles`、`GET/PUT/DELETE /system/roles/{id}`、`GET/PUT /system/roles/{id}/menus`、`GET/PUT /system/roles/{id}/apis` | `system:role:list/create/update/delete/assign` | 不可删 super_admin / 改其 code |
| system | `GET/POST /system/menus`、`GET/PUT/DELETE /system/menus/{id}` | `system:menu:list/create/update/delete` | GET 列表返回树；有子节点拒删 |
| system | `GET/POST /system/apis`、`PUT/DELETE /system/apis/{id}`、`POST /system/apis/sync` | `system:api:list/create/update/delete/sync` | 同步只补缺失不删 |
| system | `GET/POST /system/dict-types`、`PUT/DELETE /system/dict-types/{id}`、`GET/POST /system/dict-data`、`PUT/DELETE /system/dict-data/{id}` | `system:dict:list/create/update/delete` | 类型删除级联数据；data 校验类型存在 |
| example | `GET/POST /example/articles`、`GET/PUT/DELETE /example/articles/{id}` | `example:article:list/create/update/delete` | 软删除，排除 `deleted_at` |

Auth 免登录白名单（method + 完整路由模板，PR 评审后）：`POST /api/v1/auth/login`、`POST /api/v1/auth/refresh`、`POST /api/v1/auth/logout`（登出无有效 access token 时凭 refresh Cookie 撤销并清 Cookie）。

Permission loginOnly 精确白名单（method + 完整路由模板）：`GET /api/v1/auth/codes`、`GET /api/v1/user/info`、`GET /api/v1/menu/all`、`GET /api/v1/system/stats`、`GET /api/v1/system/dicts/{typeCode}`。

### 请求/响应模型（`server/internal/model`，非生成文件）
- `page.go`: `NormalizePage(page, pageSize int) (int, int)`；各模块分页结果独立类型（`UserListResult`、`RoleListResult`、`ApiListResult`、`DictTypeListResult`、`DictDataListResult`、`ArticleListResult`），字段 `list`([]*Item)、`total`、`page`、`pageSize`。
- `auth.go`: `UserInfo{userId,username,realName,avatar,roles []string,desc,homePath}`（`realName` 取 nickname、`desc` 取 remark、`homePath` 固定 `/dashboard/index`）；`RouterMeta{title,icon,order,affixTab,keepAlive,hideInMenu,menuVisibleWithForbidden}`（可选项 `omitempty`）；`RouterRecord{name,path,component,redirect,meta,children}`；`Empty struct{}`。
- `user.go`: `UserItem{id,username,nickname,avatar,email,phone,status,remark,roleIds []int64,createdAt,updatedAt}`，列表/详情均不含 password；`UserListResult`。
- `role.go`: `RoleItem{id,code,name,sort,status,remark,createdAt,updatedAt}`；`RoleMenusResult{menuIds []int64}`；`RoleApisResult{apiIds []int64}`；`RoleListResult`。
- `menu.go`: `MenuItem` 含 cl_menu 全字段（`id,parentId,type,name,path,component,redirect,icon,orderNo,permission,status,hidden,keepAlive,affixTab,forbiddenVisible,createdAt,updatedAt`）+ `children []*MenuItem`。
- `api.go`: `ApiItem{id,name,method,path,group,remark,createdAt,updatedAt}`；`ApiSyncResult{added int}`；`ApiListResult`。
- `dict.go`: `DictTypeItem`、`DictDataItem`（字段同表）；`DictTypeListResult`、`DictDataListResult`。
- `article.go`: `ArticleItem` 同表（不含 deletedAt）；`ArticleListResult`。
- `stats.go`: `Stats{userCount,roleCount,menuCount,apiCount,articleCount}`。

### API 包与控制器命名（`gf gen ctrl -m` 按 Req 名去 `Req` 生成方法名，controller 包名 `ControllerV1` + `NewV1()`）
- `server/api/auth/v1/auth.go`: `LoginReq/Res`、`RefreshReq/Res`、`LogoutReq/Res`、`CodesReq/Res`（Res 为 `[]string` 类型别名）、`UserInfoReq/Res`（Res 为 `*model.UserInfo`）、`MenuAllReq/Res`（Res 为 `[]*model.RouterRecord` 别名）。
- `server/api/system/v1/user.go`: `UserList/Get/Create/Update/Delete/ResetPassword/UpdateStatus` 的 Req/Res；`role.go`: `RoleList/Get/Create/Update/Delete/RoleMenus/RoleUpdateMenus/RoleApis/RoleUpdateApis`；`menu.go`: `MenuList/Get/Create/Update/Delete`；`api.go`: `ApiList/Create/Update/Delete/Sync`；`dict.go`: `DictTypeList/Create/Update/Delete`、`DictDataList/Create/Update/Delete`、`DictByType`；`stats.go`: `Stats`。
- `server/api/example/v1/article.go`: `ArticleList/Get/Create/Update/Delete` 的 Req/Res。
- 响应映射：详情/新增/更新返回对应 `*Item`；删除/改状态/重置密码/登出返回 `model.Empty`（data 为 `{}`）；角色菜单/API 分配返回 `{menuIds}`/`{apiIds}`；`ApiSyncRes` 为 `{added}`；列表响应为 `{list,total,page,pageSize}`；`DictByTypeRes` 为 `[]*model.DictDataItem`；`CodesRes` 为 `[]string`；`MenuAllRes` 为 `[]*model.RouterRecord`。
- 逻辑层方法名与 controller 对应（`service.User().List/Get/Create/Update/Delete/ResetPassword/UpdateStatus` 等）；`service.Auth()` 提供 `Login/Refresh/Logout/Codes/UserInfo/Menus` 与 `Configure(tokens,cfg)`；`service.Api()` 提供 `Sync`；`service.Stats()` 提供 `Get`。
- 逻辑层 struct 命名必须匹配 service 生成规则 `^s([A-Z]\w+)$`（如 `type sUser struct{}` → `IUser`/`User()`/`RegisterUser()`）；在各自包 `init(){ service.RegisterUser(New()) }`（用生成后实际的 `RegisterXxx` 名）；`gf gen service` 会生成并维护 `internal/logic/logic.go` 以空白导入各 logic 包，`router.go` 需空白导入 `internal/logic` 以触发注册。

---

## Task 1：公共契约与登录即可权限白名单

**Files:** `server/internal/consts/code.go`、`consts.go`、`server/internal/model/{page,auth,user,role,menu,api,dict,article,stats}.go`、`server/internal/middleware/permission.go`、测试 `server/internal/model/page_test.go`、`server/internal/middleware/permission_test.go`（更新）。

- [ ] 先写失败测试：`model.NormalizePage` 覆盖 `(0,0)→(1,20)`、`(-1,-5)→(1,20)`、`(2,100)→(2,100)`、`(3,101)→(3,100)`；`middleware.isLoginOnly(method,route)` 覆盖白名单 6 条（method 必须匹配）与反例（如 `POST /api/v1/user/info`、`GET /api/v1/auth/login`、其他路由）；`consts.HTTPStatus(consts.CodeBusiness.Code())==200` 且 `CodeBusiness.Code()==10000`。
- [ ] 在 `consts/code.go` 增加 `CodeBusiness = gcode.New(10000, "业务错误", nil)`（更新文件头说明：1xxxx 业务错误 HTTP 200）；在 `consts/consts.go` 增加 `RoleAdmin = "admin"`、`RoleUser = "user"`、`BuiltinAdminUsername = "admin"`。
- [ ] 创建 `server/internal/model` 各 DTO 文件（每个文件前 40 行写「约定」块：职责/修改入口/禁止事项/相关文档），按「公共接口契约」定义所有类型，时间字段用 `*gtime.Time`。
- [ ] 在 `middleware/permission.go` 定义 `var loginOnlyRoutes = map[string]struct{}{...}`（key `METHOD + " " + 完整路由模板`）与 `isLoginOnly(method, route string) bool`；`Permission` 中 `super_admin` 放行之后、`cl_api` 查询之前命中白名单直接 `Next(); return`。更新 permission.go 文件头「约定」说明。
- [ ] 在 `server/` 运行 `gofmt -l .`、`go test ./internal/model ./internal/middleware ./internal/consts ./...`、`go vet ./...`、`go build ./...`；根目录 `node scripts/check-docs.mjs`。
- [ ] 提交：`feat(server): add business model contracts and login-only permission allowlist`。

## Task 2：系统种子（角色/用户/菜单/按钮/字典/角色菜单绑定）与权限文档

**Files:** `server/internal/bootstrap/seed/seed_system.go`、`seed.go`（登记模块）、`docs/permissions.md`、`server/internal/cmd/seed_integration_test.go`（新）。

- [ ] 先写失败测试 `seed_integration_test.go`（包 `cmd`，复用现有 `TestMain` 临时 SQLite + `dbinit.Run`）：执行 `dbinit.Run` 两次后断言：角色代码集合包含 `super_admin/admin/user`，且 `super_admin` 为内置；用户 `admin` 存在、昵称「超级管理员」、`status=1`、bcrypt 校验 `123456` 通过、绑定 `super_admin`；菜单中存在 Dashboard 目录（`/dashboard`, redirect `/dashboard/index`）、DashboardHome（path `index`, component `/dashboard/index`）、System 目录（`/system`, redirect `/system/user`）及 5 个 system 页面菜单（component `/system/<page>/index`）、Example 目录（`/example`, redirect `/example/article`）与 Article 页面（component `/example/article/index`）；所有菜单的 permission 并集恰好等于 `docs/permissions.md` 的 27 个权限码；`admin` 角色绑定全部菜单；`user` 角色绑定 DashboardHome、Example 目录、ExampleArticle 页面与 `example:article:list` 按钮；字典类型 `article_category` 有 3 条数据（`tech/product/essay`）、`common_status` 有 2 条（值 `1/0`，标签 启用/禁用）；`seed.All` 含 system 模块；重复运行后各表计数不变、无重复（按唯一键/名称判重）。
- [ ] 实现 `seed_system.go`（前 40 行「约定」）：提供 `func SeedSystem(ctx context.Context) error`，全部写操作放在 `g.DB().Transaction` 中；角色按 code 判重；用户按 username 判重（bcrypt.GenerateFromPassword 用 `bcrypt.DefaultCost`）；菜单按 name 判重，用 name 查父 ID，禁止依赖固定自增 ID；`cl_role_menu` 按 (role_id, menu_id) 判重；字典类型按 code、字典数据按 (type_code, value) 判重。菜单树按「公共接口契约」与设计 §4.6/§4.8：Dashboard 目录 order 0、DashboardHome affix/keepAlive；System 目录 order 10、五个页面 order 1..5（user/role/menu/api/dict，icon 分别为 lucide:users/shield/menu/plug/book-open）；Example 目录 order 20、Article 页面 order 1；每个页面下挂 type=button 按钮节点（name 全局唯一，如 `SystemUserList/Create/Update/Delete/ResetPassword`、`SystemRoleList/Create/Update/Delete/Assign`、`SystemMenuList/Create/Update/Delete`、`SystemApiList/Create/Update/Delete/Sync`、`SystemDictList/Create/Update/Delete`、`ExampleArticleList/Create/Update/Delete`），permission 精确覆盖 27 码（`system:user:update` 含启用/禁用、`system:role:assign` 含菜单与 API、`system:dict:*` 含类型与数据）。`super_admin` 与 `admin` 角色绑定全部菜单（含按钮）；`user` 绑定 DashboardHome、Example 目录、ExampleArticle 页面、ExampleArticleList 按钮。
- [ ] 在 `seed.go` 的 `All` 登记 `Module{Name: "system", Seed: SeedSystem}`。
- [ ] 更新 `docs/permissions.md`：删除「阶段 3 落地后填写」占位，写明内置角色实际种子绑定（super_admin/admin 全部、user 仅 Dashboard+示例文章只读）、`/auth/codes` 返回逻辑与 27 码清单保持一致。
- [ ] 校验 `node scripts/check-docs.mjs` 通过（种子权限码与文档双向一致）；运行 gofmt/vet/test/build。
- [ ] 提交：`feat(server): seed built-in roles, menus, dictionaries and admin account`（含 `docs/permissions.md`）。

## Task 3：Auth 模块（登录/刷新/登出/权限码/用户信息/菜单路由树）与路由接线

**Files:** `server/api/auth/v1/auth.go`、`server/internal/controller/auth/*`（生成后补约定头与实现）、`server/internal/logic/auth/*.go`、`server/internal/service/auth.go`（生成）、`server/internal/logic/logic.go`（生成）、`server/internal/pkg/jwt/jwt.go`（加 `RefreshExpire() time.Duration`）、`server/internal/cmd/router.go`、测试 `server/internal/cmd/auth_integration_test.go`（新）、`router_test.go`（改）。

- [ ] 先写失败测试/改现有测试：
  - 在 `router_test.go` 增加/改造测试服务器辅助函数：`startProductionTestServer(t)` 用 `registerRoutesWith(s,cfg,tokens,nil)` 启动真实生产路由与种子库，`cfg` 需包含 `JWT`（CookieName `clavis_refresh_token`、RefreshExpire `time.Hour`、CookieSecure false）与 `CORS`；保留探针测试但移除会与真实 `/auth/login` 冲突的 fake `Login/LoginGet`，把公开路由探针改为 `/probe/public` 并调整 `auth.go` 白名单仅保留真实两条（若保留公开探针，可临时注册到 `publicRoutes` 仅测试？禁止：白名单固定，不增加探针；用真实 `/auth/login` 测试免登录，用 `GET /auth/login` 验证 method 不匹配 401）。
  - `auth_integration_test.go` 覆盖：`POST /auth/login` 正确 admin/123456 返回 200 `code=0`、`data.accessToken` 非空、Set-Cookie 含 `clavis_refresh_token`、`Path=/api/v1/auth`、`HttpOnly`、`SameSite=Lax`、`Max-Age` 约 refreshExpire 秒；错误密码 200 + `code=10000` 且文案中文；禁用用户（测试内直接向 `cl_user` 插入 bcrypt 用户 status=0）登录返回 10000；`GET /auth/codes` 带 admin access 返回 `code=0` 且 data 为包含 27 个种子权限码（或至少精确集合）的字符串数组；`GET /user/info` 返回 `userId/username/realName/avatar/roles/desc/homePath` 且 homePath=`/dashboard/index`；`GET /menu/all` 返回数组，顶层含 Dashboard/System/Example，DashboardHome component `/dashboard/index`、正确 meta 与 children（不含 button 节点）；无 token 访问受保护路由 401/40100；`POST /auth/refresh` 带登录 Cookie 返回 200 纯字符串（非 JSON，且不是 `{code...}`），同时返回新的 refresh Cookie；旧 refresh Cookie 再次使用返回 401/40100；`POST /auth/logout` 清 Cookie（Max-Age<0 或 MaxAge=-1）且旧 access 再访问受保护接口 401、旧 refresh 刷新 401；`GET /auth/login` 无 token 401/40100。
- [ ] 实现 `auth` API 结构：按契约定义 `LoginReq{Username,Password}`（`g.Meta path:"/auth/login" method:"post"`，`v:"required"` 等）、`LoginRes{AccessToken}`；`RefreshReq`（无字段，POST `/auth/refresh`）；`LogoutReq`；`CodesReq`（GET `/auth/codes`）；`UserInfoReq`（GET `/user/info`，注意完整 path 是 `/user/info`，同文件内 `g.Meta path:"/user/info"`）；`MenuAllReq`（GET `/menu/all`）。Res 类型按契约（含 `type CodesRes []string`、`type MenuAllRes []*model.RouterRecord`、`RefreshRes struct{}`、`UserInfoRes = model.UserInfo` 或等价别名）。所有 API 文件前 40 行写「约定」。
- [ ] 在 `jwt.Manager` 增加 `func (m *Manager) RefreshExpire() time.Duration`（返回配置的 refresh 时长，供 Cookie MaxAge 使用）。
- [ ] 实现 `internal/logic/auth`：`type sAuth struct { tokens *jwt.Manager; cookieName string; cookieSecure bool; refreshExpire time.Duration }`，`Configure(tokens *jwt.Manager, cfg config.JWT)`（或等价签名）设置依赖；`New()` 返回实例；`init(){ service.RegisterAuth(New()) }`。登录：按 username 查 `cl_user`（排除 deleted_at），bcrypt 比较，status!=1 返回 `consts.CodeBusiness` 中文错误；生成 access+refresh，写 Cookie（`gtime`/`http.SetCookie`，Path `/api/v1/auth`，HttpOnly，SameSite Lax，Secure 取配置，MaxAge `int(refreshExpire.Seconds())`），返回 accessToken。刷新：读 Cookie `tokens.ParseRefreshToken`，失败返回 `gcode.CodeUnauthorized`（40100）；查用户（排除 deleted_at、status=1）后用 `ConsumeRefreshToken` 原子消费旧 refresh jti（重复/并发重放返回 40100），再重新生成 tokens 与 Cookie，将新 access token 纯字符串写入响应（controller 中 `r.Response.Write` 或 `r.Response.WriteString` 并 return nil,nil，确保不经过 JSON 包装；注意需要设置 content-type text/plain 可选）。登出：读 cookie refresh 与 Authorization access，能解析就 `RevokeToken`（忽略无效/缺失），可解析令牌吊销写失败返回错误并保留 Cookie；全部成功后清 Cookie（同名、Path `/api/v1/auth`、MaxAge -1、HttpOnly、SameSite Lax、Secure 取配置），返回 `Empty{}`。`Codes`：super_admin 查全部 status=1 菜单 permission；否则通过 `cl_user_role JOIN cl_role(status=1) JOIN cl_role_menu JOIN cl_menu(status=1)` 取并要求 roles 来自当前用户；去重、排序（非 nil 空切片）、过滤空 permission。`UserInfo`：按当前 uid 查用户（排除 deleted_at、status=1，否则 40100），查启用角色 code 列表，映射 `UserInfo`（realName=nickname、desc=remark、homePath=/dashboard/index）。`Menus`：查询启用菜单（catalog/menu），super_admin 全量否则按用户启用角色绑定并集；按 order_no asc,id asc 构造 Vben 路由树，映射 meta（title=name、icon、order=order_no、affixTab/keepAlive/hideInMenu/menuVisibleWithForbidden 由对应 int 转 bool），component/redirect 原样，children 仅保留 catalog/menu；确保目录/页面路径/重定向与种子一致。
- [ ] 用 `gf gen service` 生成 `internal/service/auth.go` 与 `internal/logic/logic.go`（保留生成头，不手改 service），用 `gf gen ctrl -m` 生成 `internal/controller/auth` 骨架；补全 controller 方法（调用 `service.Auth()`，Refresh 写纯字符串，其余返 Res）并给所有 controller 非测试文件加「约定」头。
- [ ] 在 `router.go`：空白导入 `internal/logic`；导入 `internal/controller/auth`（后续任务追加 system/example）；`registerRoutesWith` 中调用 `authlogic.Configure(tokens, cfg.JWT)`（或 controller 暴露的等价装配函数；保持测试与生产都经 `registerRoutesWith` 自动配置）；`group.Bind(auth.NewV1())`；更新 router.go 头部约定注释。
- [ ] 运行 gofmt/vet/test/build/docs-check；确保原 `TestRegisterRoutes` 全部通过（公开路由/方法匹配改用真实登录，未知路由/错方法/OPTIONS/401/200/panic/404/openapi/swagger 保持）。
- [ ] 提交：`feat(server): implement auth module with refresh rotation and menu routes`。

## Task 4：System User 模块

**Files:** `server/api/system/v1/user.go`、`server/internal/controller/system/*`（`system.go`/`system_new.go`/`system_v1_user.go` 由 `gf gen ctrl -m` 生成后补头与实现）、`server/internal/logic/user/user.go`、`server/internal/service/*`（生成）、`router.go`（绑定 `system.NewV1()` 与空白导入 controller/system）、`server/internal/logic/logic.go`（生成更新）、测试 `server/internal/cmd/system_user_test.go`。

- [ ] 先写失败测试：`GET /system/users` admin 登录可见 admin（不含 password 字段）及分页字段；创建用户（username `testuser`、password `secret123`、nickname、roleIds 为 `user` 角色 id）返回 item 且 roleIds 正确；重复 username 返回 10000；缺 username/password 过短返回 40000 与中文消息；详情返回 roleIds；更新昵称/邮箱/状态/roleIds（不传 username/password 不可改）成功；更新 admin 的 roleIds 去掉 super_admin 返回 10000；重置密码后旧密码登录失败、新密码登录成功；禁用后登录失败；`PUT /system/users/{id}/status` 改状态；删除自己返回 10000；创建第二个 super_admin 用户并登录后删除 admin 返回 10000；删除普通用户成功后再查详情/更新返回 40400（HTTP 404）且列表不包含、重新创建同名用户返回 10000（软删除行仍占用唯一键）；不存在 id 更新/删除/重置密码/改状态返回 40400。
- [ ] 实现 `logic/user`：`sUser` 方法 `List/Get/Create/Update/Delete/ResetPassword/UpdateStatus`；`List` 接收 page/pageSize/keyword/status(*int)/roleId 等（用 model input 或参数；分页用 `model.NormalizePage`），排除 deleted_at，keyword 对 username/nickname/email/phone LIKE，status/roleId 过滤，按 id desc，分页后批量查 roleIds；`Create` 校验 username 唯一（含软删除行）、roleIds 全部存在（否则 CodeInvalidParameter「角色不存在」）、密码 6–64 字符且 UTF-8 不超过 72 字节、bcrypt cost 10，事务插入 cl_user 与 cl_user_role；`Update` 校验存在，更新可改字段与 roleIds（`req.RoleIds != nil` 时覆盖绑定；admin 必须保留 super_admin 角色）；`Delete` 拒绝自己（用 `middleware`/model 当前登录用户 `model.UserFromCtx(ctx)`）与 admin，软删除写 deleted_at 并事务删 cl_user_role；`ResetPassword` 校验密码 6–64 字符且 UTF-8 不超过 72 字节、bcrypt 更新；`UpdateStatus` 校验 0/1 更新。响应 DTO 映射不含 password。
- [ ] API 请求字段：`UserListReq{Page,PageSize int; Keyword string; Status *int; RoleId int64}`；`UserGetReq{Id int64 `in:"path"`}`；`UserCreateReq{Username,Password,Nickname,Avatar,Email,Phone string; Status *int; Remark string; RoleIds []int64}`（status 缺省按 1）；`UserUpdateReq{Id; Nickname,Avatar,Email,Phone; Status int; Remark; RoleIds []int64}`（status 必填 0/1 或按当前；更新不含 username/password）；`UserResetPasswordReq{Id; Password}`；`UserUpdateStatusReq{Id; Status}`。响应类型按契约。
- [ ] 用 `gf gen service`/`gf gen ctrl -m` 生成并按实际生成名接线（service 接口 `IUser`/`User()`/`RegisterUser`，controller `UserList/UserGet/...` 方法调用 `service.User()`）；router 绑定 `system.NewV1()` 并更新头注释；确保 controller 所有文件有约定头。
- [ ] gofmt/vet/test/build/docs-check。提交：`feat(server): implement system user management`。

## Task 5：System Role 模块（CRUD + 菜单/API 分配）

**Files:** `server/api/system/v1/role.go`、`controller/system/system_v1_role.go`（生成后实现）、`logic/role/role.go`、生成 service/日志、测试 `server/internal/cmd/system_role_test.go`。

- [ ] 先写失败测试：角色列表分页/排序（sort asc,id asc）与 keyword/status 过滤；创建角色（code `editor`、name、sort、status）成功；重复 code 10000；更新角色名称/排序/状态与 code（非内置）成功，改成已存在 code 10000；`super_admin` 不可删除（10000）、不可改 code（10000）；删除普通角色后其用户/菜单/API 关联被清理（测试可直接在每个表插入绑定或通过接口分配）；不存在角色 40400；`GET/PUT /system/roles/{id}/menus` 返回/替换 `menuIds`（不存在的 menu id 被忽略、仅保留存在的；角色不存在 40400）；`GET/PUT /system/roles/{id}/apis` 同理（测试先在 `cl_api` 直接插入测试 API 或用 ORM 插入；返回升序 apiIds，覆盖后旧绑定删除）。
- [ ] 实现 `logic/role`：`sRole` 方法 `List/Get/Create/Update/Delete/GetMenus/UpdateMenus/GetApis/UpdateApis`；`List` page/pageSize/keyword(code/name)/status(*int)；`Create` code 必填唯一、name 必填、status 缺省 1；`Update` 存在校验、code 唯一忽略自身、super_admin 不允许修改 code；`Delete` 拒绝 `consts.RoleSuperAdmin`，存在校验，事务删除 cl_role、cl_user_role、cl_role_menu、cl_role_api；`UpdateMenus` 校验角色存在，过滤 `cl_menu` 中存在的 ids（去重），事务删旧插新；`UpdateApis` 同样按 cl_api 过滤；`GetMenus/GetApis` 返回升序 ids；所有不存在目标按 CodeNotFound。
- [ ] API/请求字段：`RoleListReq{Page,PageSize,Keyword,Status *int}`；`RoleGetReq{Id}`；`RoleCreateReq{Code,Name string; Sort int; Status *int; Remark string}`；`RoleUpdateReq{Id; Code,Name; Sort; Status; Remark}`；`RoleDeleteReq{Id}`；`RoleMenuGetReq?` 注意 controller 方法名不能重复：`GET /roles/{id}/menus` Req 命名 `RoleMenusReq` → 方法 `RoleMenus`，PUT 命名 `RoleUpdateMenusReq` → `RoleUpdateMenus`；APIs 同理 `RoleApisReq`/`RoleUpdateApisReq`；请求字段 `MenuIds []int64`/`ApiIds []int64`。Res 为 Empty/Item/列表/`model.RoleMenusResult`/`model.RoleApisResult`。
- [ ] 生成 controller/service 并按生成名接线，补约定头；gofmt/vet/test/build/docs-check。提交：`feat(server): implement system role management and assignments`。

## Task 6：System Menu 模块（树查询与 CRUD）

**Files:** `server/api/system/v1/menu.go`、`controller/system/system_v1_menu.go`、`logic/menu/menu.go`、测试 `server/internal/cmd/system_menu_test.go`。

- [ ] 先写失败测试：`GET /system/menus`（admin）返回树，顶层含 Dashboard/System/Example，每个节点有 children 字段（无子节点为空数组或省略，按 JSON 断言解析）；keyword 过滤（如 `role` 只命中 SystemRole 及祖先 System）保留祖先；status 过滤返回对应状态节点及祖先；`GET /system/menus/{id}` 返回单节点；创建 catalog/menu/button（parentId 为现有 id）成功；重复 name 10000；type 非法/父节点不存在/父节点是自己/父节点为后代 40000 或 10000（按实现约定统一：类型/父节点不存在/环用 40000 文案中文）；更新名称/排序/父节点/权限成功，环检测生效；删除有子节点的菜单返回 10000；删除叶子菜单成功并清理 cl_role_menu 绑定；不存在 id 40400；创建带 permission 的按钮节点后可被 `/auth/codes` 反映（用新角色绑定或 super_admin 返回全量验证）。
- [ ] 实现 `logic/menu`：`sMenu` 方法 `List/Get/Create/Update/Delete`；`List` 按 keyword/status 过滤并保留祖先、构造树（`parent_id=0` 为根，按 order_no,id 排序），复用/抽取树构造辅助（可与 auth 菜单树各自独立实现，或导出共享辅助包但保持 logic 依赖清晰）；`Get` 返回节点；`Create` 校验 name 唯一、parent 存在（parentId=0 允许）、type 仅 `catalog|menu|button`、status 0/1、hidden/keepAlive/affixTab/forbiddenVisible 0/1；`Update` 校验存在、name 唯一忽略自身、parent 合法且非自身或后代（沿 parent 链检测）；`Delete` 存在校验、存在子节点（parent_id=id，含任意类型）返回 CodeBusiness「请先删除子菜单」，事务删除 cl_role_menu 与 cl_menu。
- [ ] API：`MenuListReq{Keyword string; Status *int}`（GET `/menus`，Res `[]*model.MenuItem` 树）；`MenuGetReq{Id}`；`MenuCreateReq{ParentId int64; Type,Name,Path,Component,Redirect,Icon string; OrderNo int; Permission string; Status *int; Hidden,KeepAlive,AffixTab,ForbiddenVisible *int}`（默认 status 1、其余 0）；`MenuUpdateReq` 同字段 + Id（status 必填 0/1）；`MenuDeleteReq{Id}`；Res 按契约。生成 controller/service 接线并补约定头；gofmt/vet/test/build/docs-check。提交：`feat(server): implement system menu tree and management`。

## Task 7：System API 模块（CRUD + 路由同步 + 启动同步 + 默认角色 API 绑定）

**Files:** `server/api/system/v1/api.go`、`controller/system/system_v1_api.go`、`logic/api/api.go`、`internal/pkg/routeinfo`（新辅助包，扫描路由）或逻辑内辅助、`server/internal/bootstrap/seed/seed_system.go`（新增 `EnsureDefaultRoleAPIBindings`）、`server/internal/cmd/server.go`（启动同步）、测试 `server/internal/cmd/system_api_test.go`。

- [ ] 先写失败测试：API 列表分页/keyword(name/path)/method/group 过滤；创建 API（method 小写自动转大写或校验，path 以 `/api/v1/` 开头，name 必填）成功；method 非法/path 非法返回 40000；重复 `(method,path)` 10000；更新/删除成功，删除清理 `cl_role_api`；`POST /system/apis/sync` 扫描真实注册路由，首次调用（若启动未自动同步）补充缺失且返回 `added>0`，再次调用返回 `added=0`（幂等）；同步列表包含所有阶段 3 业务路由模板且不包含 `/api/v1/unknown`、OPTIONS/HEAD、全局中间件路径、`/api.json`、`/swagger`；手动新增的 API 记录不会被 sync 删除；`EnsureDefaultRoleAPIBindings`/sync 后 `admin` 角色绑定全部 `cl_api`，`user` 角色绑定登录即可 5 条（codes/user/info/menu/all/stats/dicts）与示例文章 GET 列表/详情及 logout（精确 method+path 集合），重复执行幂等；权限测试（至此 API 已登记）：admin 角色用户访问 `GET /system/users` 200 且可写（admin 绑所有 API）；`user` 角色用户访问 `GET /example/articles` 200、访问 `GET /system/users` 返回 403/40300、访问登录即可接口 200；绑定 `system:user:list` 权限（给 user 角色分配对应 API 或临时改绑定）后访问即时生效（后续请求即可 200）；未带 token 401；启动同步：构造带 `SyncApiOnStart=true` 的装配（可用测试直接调用 helper 或启动 `runServer` 配置验证）后 `cl_api` 含业务路由，`SyncApiOnStart=false` 不自动补。
- [ ] 实现路由扫描辅助：从当前 `*ghttp.Server.GetRoutes()` 取路由项，过滤 `Route` 以 `/api/v1/` 开头、`Method` 为 GET/POST/PUT/DELETE/PATCH（排除 OPTIONS/HEAD/ALL）、`Handler` 非 nil 且 `Handler.Type` 为业务 handler（排除 middleware 类型；实际值需在实现时用测试确认，可基于 Handler.Type 常量过滤并排除 `HandlerTypeMiddleware` 与 handler name 含中间件标识）；返回去重后的 `[]Route{Method,Path,Name,Group}`（Name 用 handler 名称或 `METHOD path` 兜底；Group 取 `/api/v1/` 后第一段，如 `system`/`auth`/`example`）。
- [ ] 实现 `logic/api`：`sApi` 方法 `List/Create/Update/Delete/Sync`；`List` page/pageSize/keyword(name/path)/method/group，按 id desc；`Create` name required、method 转大写并仅允许 GET/POST/PUT/DELETE/PATCH、path required 且前缀 `/api/v1/`、group 缺省取路径段，唯一冲突 10000；`Update` 存在校验、同样校验唯一忽略自身；`Delete` 存在校验并事务删 `cl_role_api`；`Sync` 用当前 server（`ghttp.RequestFromCtx(ctx).Server`）路由，按 `(method,path)` 查 `cl_api` 补缺失，added 计数；sync 完成后调用 `seed.EnsureDefaultRoleAPIBindings(ctx)`（放 seed 包避免 logic 反向依赖——可在 sync 或调用方执行，确保手动 sync 也绑定默认角色；注意避免 import cycle：logic/system/api 可 import bootstrap/seed，seed 只依赖 dao/g.DB，不依赖 logic，可行）。
- [ ] 在 `seed_system.go` 增加 `func EnsureDefaultRoleAPIBindings(ctx context.Context) error`：按 role code 查角色 id；admin 查全部 cl_api；user 按精确 `(method,path)` 列表查询 cl_api（GET `/api/v1/auth/codes`、GET `/api/v1/user/info`、GET `/api/v1/menu/all`、GET `/api/v1/system/stats`、GET `/api/v1/system/dicts/{typeCode}`、GET `/api/v1/example/articles`、GET `/api/v1/example/articles/{id}`、POST `/api/v1/auth/logout`）；事务中按 (role_id, api_id) 判重补插；角色不存在返回错误（启动时 seed 已保证存在）。同步更新 seed_system_test？Task 2 测试已存在，新增函数在 Task 7 测试覆盖。
- [ ] 启动同步不能早于 GoFrame preBind 路由绑定：在 `registerRoutesWith` 末尾用 `s.Plugin(&apiSyncPlugin{cfg: cfg})` 挂载插件，在 `Server.Start` 完成 preBind 后、开始监听前执行 `syncAPIsOnStart`（调用 `SyncWithServer` 并记录日志）；未发现业务路由或同步失败返回错误并阻止启动；`server.go` 的 `runServer` 只保留 registerRoutes → s.Run()。注意服务 `ghttp.RequestFromCtx(ctx).Server` 在启动阶段无请求上下文时可能为空：给 `Api.Sync` 增加可选 server 参数/内部 `SyncWithServer(ctx, s)`，启动路径直接传入 `s`，controller 路径从 `ghttp.RequestFromCtx(ctx).Server` 传入；保持 `service.Api().Sync(ctx)` 可用（无 server ctx 时回退）。同步 server.go 与 config.yaml 注释（`app.syncApiOnStart` 已实现，移除「阶段 3 接入」）。
- [ ] API 请求/响应按契约（`ApiSyncRes{Added int}`），生成 controller/service 并接线、补约定头；gofmt/vet/test/build/docs-check。提交：`feat(server): implement system api management and route sync`。

## Task 8：System Dict 模块与 Stats

**Files:** `server/api/system/v1/dict.go`、`stats.go`、`controller/system/system_v1_dict.go`、`system_v1_stats.go`、`logic/dict/dict.go`、`logic/stats/stats.go`、测试 `server/internal/cmd/system_dict_stats_test.go`。

- [ ] 先写失败测试：字典类型列表分页/keyword/status 过滤；创建类型（code `priority`、name `优先级`）成功，重复 code 10000；更新类型（改 name/status；若支持 code 变更则校验唯一并级联 data.type_code，建议实现为可改并级联，测试验证）；删除类型事务级联删除其 dict_data；字典数据列表按 typeCode/keyword/status 分页；创建数据校验 typeCode 存在（不存在 40000）、label/value 必填、typeCode+value 唯一 10000；更新/删除数据成功；`GET /system/dicts/{typeCode}` 对启用类型返回仅 status=1 数据按 sort asc,id asc，对禁用类型或不存在类型返回空数组（登录即可，user 角色也可访问）；`GET /system/stats` 登录即可，返回五项计数（在创建/删除前后断言变化；userCount 排除软删除，articleCount 排除软删除）。
- [ ] 实现 `logic/dict`：`sDict` 方法 `TypeList/TypeCreate/TypeUpdate/TypeDelete/DataList/DataCreate/DataUpdate/DataDelete/ByType`；类型排序 id desc（或 code asc，按契约无指定，选定 id desc 并测试）；类型 code 唯一；`TypeDelete` 事务删 `cl_dict_data` where type_code 后删类型；`TypeUpdate` 若 code 变更则校验唯一并在事务中更新子表 type_code；数据 `DataList` page/pageSize/typeCode/keyword(label/value)/status，按 sort asc,id asc；`DataCreate/Update` 校验 typeCode 存在、label/value required、唯一；`ByType` 查启用类型（status=1），不存在/禁用返回空切片，查 status=1 数据 sort asc,id asc。
- [ ] 实现 `logic/stats`：`sStats` 方法 `Get(ctx)`（service 名 `Stats()`，接口 `IStats`）；查询 `cl_user`/`cl_example_article` 排除 deleted_at、`cl_role`/`cl_menu`/`cl_api` 全表计数。
- [ ] API 请求字段：`DictTypeListReq{Page,PageSize,Keyword string; Status *int}`；`DictTypeCreateReq{Code,Name string; Status *int; Remark string}`；`DictTypeUpdateReq{Id int64; Code,Name string; Status int; Remark string}`；`DictTypeDeleteReq{Id}`；`DictDataListReq{Page,PageSize int; TypeCode,Keyword string; Status *int}`；`DictDataCreateReq{TypeCode,Label,Value string; Sort int; Status *int; Remark string}`；`DictDataUpdateReq{Id int64; TypeCode,Label,Value string; Sort,Status int; Remark string}`；`DictDataDeleteReq{Id}`；`DictByTypeReq{TypeCode string `in:"path"`}`（GET `/system/dicts/{typeCode}`；不带 Permission 权限码，loginOnly 白名单）。`StatsReq`（GET `/system/stats`）。生成 controller/service 并接线、补约定头；gofmt/vet/test/build/docs-check。提交：`feat(server): implement system dictionaries and stats`。

## Task 9：Example 模块、示例种子与冒烟脚本

**Files:** `server/api/example/v1/article.go`、`controller/example/*`、`logic/example/article.go`、`seed_example.go`、`seed.go`（登记 example）、`router.go`（绑定 `example.NewV1()`）、`server/hack/smoke.sh`（新，可执行位）、测试 `server/internal/cmd/example_integration_test.go`。

- [ ] 先写失败测试：文章列表分页、keyword(title)/category/status 过滤、id desc、排除 deleted_at；创建文章（title required；缺 title 40000）成功返回 item；详情；更新 title/category/status/author/content 成功；删除后详情/更新/删除返回 40400（HTTP 404），列表不含、stats articleCount 减少 1；不存在 id 40400；种子文章 3 条存在且标题固定，`dbinit.Run` 两次不重复（按 title 判重）；`seed.All` 含 example；`user` 角色可访问文章列表接口（权限在 Task 7 绑定），无 token 401。
- [ ] 实现 `logic/example`：`sArticle` 方法 `List/Get/Create/Update/Delete`；标题必填，category/author/content 可空，status 默认 1（0/1）；列表排除 deleted_at，按 id desc；`Delete` 软删除写 `deleted_at = gtime.Now()`（用 `Update` 写 `deleted_at` 字段，确保更新条件包含 id 且 deleted_at is null）；不存在/已删除统一 CodeNotFound。
- [ ] API 请求字段：`ArticleListReq{Page,PageSize int; Keyword,Category string; Status *int}`；`ArticleGetReq{Id}`；`ArticleCreateReq{Title,Category,Author,Content string; Status *int}`；`ArticleUpdateReq{Id int64; Title,Category,Status,Author,Content ...}`（status 必填 0/1）；`ArticleDeleteReq{Id}`；响应按契约。生成 controller/service 并接线、补约定头。
- [ ] 实现 `seed_example.go`（前 40 行「约定」）：`SeedExample(ctx)` 事务中按 title 查询 `cl_example_article`（含软删除行，不重复建）插入 3 篇示例（类别 `tech`/`product`/`essay`，status=1，author `Clavis`，中文标题与正文），并在 `seed.All` 登记 `example`（放在 system 后）。
- [ ] 编写 `server/hack/smoke.sh`（UTF-8，bash，`set -euo pipefail`）：支持环境变量 `BASE_URL`（默认 `http://127.0.0.1:8000`）、`ADMIN_USER`（默认 `admin`）、`ADMIN_PASS`（默认 `123456`）；用 `curl --noproxy '*' --silent --show-error --fail`（或手动检查 code）完成：登录取得 access token（解析 JSON 用 `python3`/`node`，避免依赖 jq 或优先内建解析；项目环境有 node/python3，选择简单稳健的 `node -e`/`python3 -c` 并写清依赖）→ 调 `/auth/codes` 验证 200 且 code=0 → 调 `/example/articles` 列表 → 创建测试文章 → 删除测试文章；任一步失败打印响应并以非零退出，成功输出成功摘要。确保脚本可执行（`chmod +x`）。
- [ ] 实际启动临时服务（临时端口 + 临时 SQLite 配置，通过 `.env` 或环境变量 `GF_SERVER_ADDRESS`、`GF_DATABASE_DEFAULT_LINK`、`GF_JWT_SECRET`，使用 `db:init` 后启动，等待监听，执行 `BASE_URL=... bash server/hack/smoke.sh`，结束后关闭进程并清理临时文件；不要使用被占用的 8000 端口）。
- [ ] gofmt/vet/test/build/docs-check/license-check。提交：`feat(server): implement example articles, seed data and smoke script`（含 `server/hack/smoke.sh`）。

## Task 10：文档收口与全量验证

**Files:** `docs/extension.md`、`docs/backend.md`、`docs/permissions.md`、`docs/database.md`、`docs/configuration.md`、`docs/architecture.md`、`docs/development.md`、`docs/roadmap.md`（如阶段标记需更新）、`CHANGELOG.md`、必要时 `README.md`/`README.en.md`（仅若阶段说明已过时）。

- [ ] 逐文档核对并更新：
  - `docs/extension.md`：把阶段 3 标记改为已落地；以 `example/article` 为实证完整走一遍新增模块步骤（api 结构/g.Meta、controller 生成与约定头、logic 注册、router 绑定、权限码、种子、测试、文档/CHANGELOG）；说明业务错误码 10000/40000/40400、loginOnly 白名单、service/logic 注册与 `logic.go` 空白导入、生成文件头。
  - `docs/backend.md`：补 `internal/logic` 与 `internal/service` 生成/注册说明、DTO 在 `internal/model`、认证/RBAC/白名单、错误码映射、软删除与事务约定、`gf gen service` 会生成 `logic/logic.go`。
  - `docs/permissions.md`：核对 27 码与 seed、内置角色实际绑定、loginOnly 列表、API 同步与默认绑定说明。
  - `docs/database.md`：核对 10 表字段与种子说明（无需改 DDL；如有表/字段描述差异则修正，不手改 DDL）。
  - `docs/configuration.md`：补 `app.syncApiOnStart` 已生效说明、CORS 默认值（阶段 2 已改）与本期相关配置说明；校对环境变量文案（避免声称 `.env.example` 包含全部变量；阶段 2 minor 修复文案）。
  - `docs/architecture.md`：错误码表新增 `10000 业务错误`、loginOnly 白名单与权限判定流程、auth 模块与 refresh 轮换/登出、路由同步机制。
  - `docs/development.md`：默认账号 admin/123456 现已真实可用，补充种子说明、smoke 脚本用法与依赖。
  - `docs/roadmap.md`：标记阶段 3 已完成、下一阶段（如阶段 4 前端）状态按设计更新；只改与现状一致的描述。
  - `CHANGELOG.md`：`Unreleased` 的 Added/Changed 等段记录阶段 3 全部模块、种子、sync、smoke、文档；保持格式。
- [ ] 检查仓库无第三方 admin 框架痕迹（尤其新增文案/注释/UI 字段名）。
- [ ] 最终全量验证：`cd server && gofmt -l . && go vet ./... && go test ./... -count=1 && go build ./...`；根目录 `node scripts/check-docs.mjs`、`make license-check`、`git diff --check`；重新运行一次临时库 `db:init` 两次与冒烟脚本（可选但建议）。
- [ ] 提交：`docs: sync stage 3 server business docs and changelog`。

---

## 完成标准（供整体评审）
1. 设计 §4.3–§4.9 所有接口按契约实现，真实 HTTP 集成测试覆盖 §6.1 的 8 类场景与各模块 CRUD/守卫/软删除/分页/校验/同步/种子幂等；`go test ./... -count=1` 全通过。
2. `server/hack/smoke.sh` 在临时库+临时端口实测全绿，脚本无硬编码 8000 端口。
3. 全部 27 个权限码在 seed 与 `docs/permissions.md` 一致，`docs-check` 通过；`license-check` 通过；工作区干净。
4. 文档（extension/backend/permissions/database/configuration/architecture/development/roadmap）与 `CHANGELOG.md` 同提交更新，无阶段 2 遗留的「阶段 3 接入」占位或与实现矛盾的描述。
5. 无第三方 admin 框架痕迹；生成文件未被手改（`git diff` 核对 service/ctrl 仅按生成器结果与必要实现/约定头）。
