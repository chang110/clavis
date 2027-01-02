# Clavis 服务端底座实现计划（阶段 2）

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 建立可运行、可测试、可生成的 GoFrame 后端底座：工程与配置、统一响应/错误码、JWT 双 token、基础中间件（CORS/RequestLog/Response/Auth/Permission）、`db:init`（DDL + Go 种子框架）、10 张表的 dao/entity/do，以及配套测试、CI 与文档。

**Architecture:** 后端位于 `server/`，Go module 为 `github.com/chang110/clavis`。`main.go` 只注册数据库驱动并运行 `internal/cmd.Main`；`cmd` 负责加载强类型配置、构建 JWT Manager、注册唯一的路由/中间件分组；`internal/middleware` 以工厂函数提供中间件；`internal/pkg/jwt` 负责 token 与黑名单；`internal/bootstrap/dbinit` 执行嵌入的 DDL（`manifest/sql`）并调用 `internal/bootstrap/seed` 的有序种子；`internal/dao`、`internal/model/{entity,do}` 由 `gf gen dao` 生成。

**Tech Stack:** Go 1.25.0、GoFrame v2.10.7（含 `contrib/drivers/mysql/v2`、`contrib/drivers/sqlite/v2`）、`github.com/golang-jwt/jwt/v5`、MySQL 8 / SQLite（本地默认）、`gf` CLI v2.10.7（仅开发期生成 dao）。

**关联设计：** `docs/superpowers/specs/2027-01-01-clavis-design.md` §1.1、§3、§4.1–§4.4、§4.7、§4.8、§6.1、§7 阶段 2、§10、§12；阶段 1 计划 `docs/superpowers/plans/2027-01-01-01-repo-skeleton.md`。

---

## 阶段边界

- 本阶段只做“底座”，**不实现业务接口**：不创建 `api/<module>/v1`、`internal/controller`、`internal/logic`、`internal/service`，不写 auth/system/example 的控制器与业务逻辑（阶段 3）。
- 不写真实业务种子数据（admin 用户、角色、菜单树、字典、示例文章在阶段 3 的 `seed_<module>.go` 中实现）；本阶段落地 Go 种子框架，`seed.All` 初始为空。
- 不运行 `gf gen ctrl` / `gf gen service`（尚无 api/logic）；只运行 `gf gen dao` 生成 10 张表的 `dao`、`entity`、`do`。
- 不修改 `web/`，不添加部署模板。
- 阶段 2 完成标准（设计 §7）：`cd server && go run main.go db:init` 成功且幂等；`go run main.go` 能启动服务并访问 `/api.json`；`go vet ./... && go test ./...` 通过；对应文档已更新且其中命令实测可跑。

## 关键设计决策

1. **Go module 路径**：`server/go.mod` 声明 `module github.com/chang110/clavis`（与设计 §1 一致）；仓库内导入使用 `github.com/chang110/clavis/internal/...`、`github.com/chang110/clavis/manifest/sql`。
2. **配置一次性加载注入**：`internal/config.Load(ctx)` 把 `manifest/config/config.yaml` 读成强类型 `Config`（带时长解析与校验），在 `cmd` 启动时注入中间件与 JWT；业务代码不散落 `g.Cfg().MustGet`。配置测试用 GoFrame `AdapterFile.SetContent` 注入 YAML。
3. **中间件工厂 + 顺序**：中间件以工厂形式返回 `ghttp.HandlerFunc`，便于注入配置与 token manager、便于单测。注册顺序为 `CORS → RequestLog → Response → Auth → Permission`；与设计文档示意（Response 在 RequestLog 前）相比，把 `RequestLog` 放在 `Response` 外层，因为日志需要记录 `Response` 包装后的最终 HTTP 状态。同步更新 `docs/architecture.md`、`docs/extension.md`。
4. **响应包装**：`middleware.Response` 在 handler 未直接写响应时统一输出 `{code,message,data}`，HTTP 状态由 `consts.HTTPStatus(code)` 唯一映射；handler 已写响应（如 `/auth/refresh` 纯字符串）时因 `BufferLength() > 0` 跳过包装。
5. **JWT**：HS256；access/refresh 使用自定义 claim `typ`（`access` / `refresh`）区分，解析时校验类型、签名、过期、issuer；access payload `{uid, username, roles[], typ, iss, sub, jti, iat, exp}`。黑名单按 jti 存储，默认本地 `gcache`，配置 `redis.address` 时改用 Redis；`RevokeToken` 按剩余有效期设置 TTL。
6. **种子框架签名冲突处理**：同一 `package seed` 下多个 `seed_<module>.go` 不能都导出 `Seed`。约定每个模块文件导出 `Seed<Module>(ctx)`（如 `SeedSystem`、`SeedExample`），在 `seed.All` 中登记 `{Name, Seed}`；同步更新 `docs/database.md`、`docs/extension.md` 的表述。
7. **DDL 嵌入二进制**：`server/manifest/sql/embed.go`（包名 `sqlfs`）用 `//go:embed mysql.sql sqlite.sql` 嵌入 DDL，`db:init` 不依赖当前工作目录；驱动名由 `database.default.link` 的前缀判断（`mysql` / `sqlite`）。MySQL 的 DDL 会自动提交，失败无法整体回滚：返回错误、进程非零退出，修复后依靠幂等重跑。
8. **权限判定**：以 token 中 `roles` 为准；`super_admin` 直接放行；按 `(method, route.Route)` 查 `cl_api`，未登记默认拒绝（fail-closed，40300），仅 `loginOnly` 白名单例外；已登记则通过 `cl_role_api JOIN cl_role`（`cl_role.status=1` 且 `code IN roles`）判断，命中失败返回 40300。
9. **DDL 细节**：关系表（`cl_user_role` / `cl_role_menu` / `cl_role_api`）带 `created_at`；业务主表带 `created_at` / `updated_at`；`cl_user`、`cl_example_article` 带 `deleted_at`。`cl_api.group` 是 MySQL 保留字：MySQL 文件用反引号，SQLite 文件用双引号。
10. **文档同提交**：每个 Task 的 commit 只包含该 Task 文件；Task 10 统一同步文档与声明，并在阶段 2 收尾时保证 `node scripts/check-docs.mjs` 通过（新增关键文件头必须在前 40 行含「约定」）。

## 文件结构（本计划产出/修改）

| 文件 | 职责 |
|---|---|
| `server/go.mod` / `server/go.sum` | Go module 与依赖锁定 |
| `server/main.go` | 进程入口：注册 mysql/sqlite 驱动，启动 `cmd.Main` |
| `server/.env.example` | 后端环境变量示例（`GF_` 前缀） |
| `server/hack/config.yaml` | 仅开发期 `gf gen dao` 使用的本地 SQLite 连接配置 |
| `server/manifest/config/config.yaml` | 后端配置唯一来源（含行内注释） |
| `server/manifest/sql/{mysql,sqlite}.sql` | 幂等建表 DDL（两份同步，只含 DDL） |
| `server/manifest/sql/embed.go` + `embed_test.go` | 嵌入 DDL 的 `sqlfs` 包与测试 |
| `server/internal/config/config.go` + `config_test.go` | 强类型配置加载与校验 |
| `server/internal/consts/code.go` + `consts.go` + `code_test.go` | 错误码分段、HTTP 状态映射、角色常量 |
| `server/internal/model/response.go` | 统一响应结构 `model.Response` |
| `server/internal/model/context.go` | 请求上下文当前用户 `ContextUser` / `WithUser` / `UserFromCtx` |
| `server/internal/pkg/jwt/jwt.go` + `blacklist.go` + 测试 | JWT 签发/解析/吊销与黑名单（gcache / Redis） |
| `server/internal/bootstrap/seed/seed.go` + `seed_test.go` | 有序种子框架 `Module` / `All` / `Run` |
| `server/internal/bootstrap/dbinit/dbinit.go` + `split.go` + 测试 | `db:init`：DDL 执行 + 种子调用、语句拆分 |
| `server/internal/middleware/{response,auth,cors,request_log,permission}.go` + 测试 | 五个中间件及 `helpers_test.go` |
| `server/internal/cmd/cmd.go` + `server.go` + `router.go` | 子命令（默认启动 / `db:init`）、服务装配、唯一路由注册处 |
| `server/internal/dao/**`、`server/internal/model/entity/**`、`server/internal/model/do/**` | `gf gen dao` 生成（10 张表；禁止手改） |
| `THIRD_PARTY_NOTICES.md` | 更新 Go 直接依赖表 |
| `docs/architecture.md` / `configuration.md` / `database.md` / `development.md` / `backend.md` / `extension.md` | 同步阶段 2 实现与约定 |
| `.github/workflows/ci.yml` | 追加 `server` job（go vet/test/build） |
| `CHANGELOG.md` | `Unreleased` 追加阶段 2 条目 |

---

### Task 1: GoFrame 工程初始化、配置与 .env 示例

**Files:**
- Create: `server/go.mod`（`go mod init` 生成后提交）
- Create: `server/manifest/config/config.yaml`
- Create: `server/.env.example`
- Create: `server/hack/config.yaml`
- Create: `server/internal/config/config.go`
- Test: `server/internal/config/config_test.go`

- [ ] **Step 1: 初始化 Go module 并拉取 GoFrame**

```bash
cd /root/project/clavis/server
go mod init github.com/chang110/clavis
go mod edit -go=1.25.0
go get github.com/gogf/gf/v2@v2.10.7
```

Expected: 生成 `server/go.mod`，`go` 行为 `go 1.25.0`，`require` 含 `github.com/gogf/gf/v2 v2.10.7`；如本机 Go 工具链低于 1.25，先 `go env -w GOTOOLCHAIN=auto`。

- [ ] **Step 2: 创建 `server/manifest/config/config.yaml`**

```yaml
# 约定（详见 docs/configuration.md）：
# - 本文件是后端配置的唯一来源；每个配置项必须有行内注释，改后同步 docs/configuration.md 与 server/.env.example。
# - 环境变量可用 GF_ 前缀覆盖（如 GF_SERVER_ADDRESS、GF_DATABASE_DEFAULT_LINK、GF_JWT_SECRET）。
# - 默认使用 SQLite（执行目录下的 clavis.db）；jwt.secret 必须提供至少 32 字节随机密钥（可经 GF_JWT_SECRET 注入），为空/占位值会拒绝启动；生产改用 MySQL 并关闭 database.debug。
server:
  address: ":8000"                        # HTTP 监听地址
  openapiPath: "/api.json"                # OpenAPI JSON 路径
  swaggerPath: "/swagger"                 # Swagger UI 路径
logger:
  level: "all"                            # 日志级别
  stdout: true                            # 是否输出到标准输出
database:
  default:
    link: "sqlite::@file(./clavis.db)"     # 默认 SQLite；MySQL 示例：mysql:user:pass@tcp(127.0.0.1:3306)/clavis?loc=Local&parseTime=true
    debug: true                           # 是否打印 SQL 调试日志（生产置 false）
jwt:
  secret: ""                              # 必填：至少 32 字节随机密钥（如 openssl rand -hex 32 生成后经 GF_JWT_SECRET 注入）；为空或占位值拒绝启动
  accessExpire: "30m"                     # access token 有效期（time.ParseDuration 格式）
  refreshExpire: "168h"                   # refresh token 有效期（7 天）
  cookieName: "clavis_refresh_token"      # refresh token 的 HttpOnly Cookie 名
  cookieSecure: false                     # 生产 HTTPS 环境置 true
redis:
  address: ""                             # 可选；配置后 JWT 黑名单改用 Redis，否则使用本地 gcache
cors:
  allowOrigins: "http://localhost:5777,http://127.0.0.1:5777" # 允许的来源，逗号分隔；显式来源允许 credentials；* 表示任意来源但不允许 credentials
app:
  syncApiOnStart: true                    # 启动时自动补齐 cl_api 缺失路由（阶段 3 接入）
```

- [ ] **Step 3: 创建 `server/hack/config.yaml`**

```yaml
# 约定（详见 docs/backend.md）：
# - 本文件仅供开发期 `gf gen dao` 等代码生成使用，不参与服务运行。
# - 连接信息仅指向本地 SQLite（server/clavis.db），不得写入真实生产密钥。
# - 改 DDL 后先执行 `cd server && go run main.go db:init`，再执行 `gf gen dao`。
gfcli:
  gen:
    dao:
      link: "sqlite::@file(./clavis.db)"
```

- [ ] **Step 4: 创建 `server/.env.example`**

```dotenv
# 约定（详见 docs/configuration.md）：
# - 复制为 server/.env 后由 internal/config 的 ApplyEnvOverrides 显式加载；.env 已被 .gitignore 忽略，禁止提交真实密钥。
# - 环境变量覆盖由 ApplyEnvOverrides 显式应用，使用 GF_ 前缀，对应 manifest/config/config.yaml 的配置路径。
GF_SERVER_ADDRESS=:8000
# SQLite（默认）：
GF_DATABASE_DEFAULT_LINK=sqlite::@file(./clavis.db)
# MySQL 示例：
# GF_DATABASE_DEFAULT_LINK=mysql:root:root@tcp(127.0.0.1:3306)/clavis?loc=Local&parseTime=true
GF_DATABASE_DEFAULT_DEBUG=false
# JWT 签名密钥（必填，至少 32 字节；生成：openssl rand -hex 32）
GF_JWT_SECRET=
GF_REDIS_ADDRESS=
# 跨域来源（显式列出的来源允许携带 Cookie；* 不发送 credentials）：
GF_CORS_ALLOWORIGINS=http://localhost:5777,http://127.0.0.1:5777
```

- [ ] **Step 5: 创建 `server/internal/config/config.go`**

```go
// Package config 负责加载并校验 Clavis 后端配置。
//
// 约定（详见 docs/configuration.md）：
//   - 配置项唯一来源是 server/manifest/config/config.yaml；新增/删除配置项时同步 docs/configuration.md 与 server/.env.example。
//   - 本包只做配置读取与类型化；业务代码通过 Load 读取后注入（或从依赖中获得），不要把 g.Cfg().MustGet 散落在业务逻辑里。
//   - 环境变量覆盖沿用 GoFrame 的 GF_ 前缀机制，不另造前缀。
package config

import (
	"context"
	"strings"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

// Config 是后端运行所需的配置聚合。
type Config struct {
	JWT   JWT
	CORS  CORS
	App   App
	Redis Redis
}

// JWT 是 JWT 与 refresh Cookie 配置。
type JWT struct {
	Secret        string
	AccessExpire  string
	RefreshExpire string
	CookieName    string
	CookieSecure  bool
}

// CORS 是跨域配置。
type CORS struct {
	AllowOrigins string
}

// App 是应用行为配置。
type App struct {
	SyncApiOnStart bool
}

// Redis 是可选 Redis 配置（address 为空时使用本地 gcache）。
type Redis struct {
	Address string
}

const (
	// minJWTSecretBytes 是 HS256 签名密钥的最小长度（256 位）。
	minJWTSecretBytes = 32
	// placeholderJWTSecret 是历史文档/示例中出现过的公开占位密钥，必须拒绝启动。
	placeholderJWTSecret = "change-me-in-production"
)

// Load 从 GoFrame 配置（manifest/config/config.yaml + 环境变量覆盖）读取并校验配置。
func Load(ctx context.Context) (*Config, error) {
	cfg := &Config{
		JWT: JWT{
			Secret:        g.Cfg().MustGet(ctx, "jwt.secret").String(),
			AccessExpire:  g.Cfg().MustGet(ctx, "jwt.accessExpire").String(),
			RefreshExpire: g.Cfg().MustGet(ctx, "jwt.refreshExpire").String(),
			CookieName:    g.Cfg().MustGet(ctx, "jwt.cookieName").String(),
			CookieSecure:  g.Cfg().MustGet(ctx, "jwt.cookieSecure").Bool(),
		},
		CORS: CORS{
			AllowOrigins: g.Cfg().MustGet(ctx, "cors.allowOrigins").String(),
		},
		App: App{
			SyncApiOnStart: g.Cfg().MustGet(ctx, "app.syncApiOnStart").Bool(),
		},
		Redis: Redis{
			Address: g.Cfg().MustGet(ctx, "redis.address").String(),
		},
	}
	if err := validateJWTSecret(cfg.JWT.Secret); err != nil {
		return nil, err
	}
	if cfg.JWT.CookieName == "" {
		return nil, gerror.New("配置 jwt.cookieName 不能为空")
	}
	if _, err := cfg.JWT.AccessExpireDuration(); err != nil {
		return nil, err
	}
	if _, err := cfg.JWT.RefreshExpireDuration(); err != nil {
		return nil, err
	}
	return cfg, nil
}

// validateJWTSecret 拒绝空值、公开占位值与长度不足的 JWT 密钥，避免以弱密钥启动。
func validateJWTSecret(secret string) error {
	trimmed := strings.TrimSpace(secret)
	if trimmed == "" {
		return gerror.New("配置 jwt.secret 不能为空（至少 32 字节随机密钥，可用 GF_JWT_SECRET 注入）")
	}
	if trimmed == placeholderJWTSecret {
		return gerror.New("配置 jwt.secret 不能使用公开占位值，请通过 GF_JWT_SECRET 提供至少 32 字节随机密钥")
	}
	if len(trimmed) < minJWTSecretBytes {
		return gerror.Newf("配置 jwt.secret 长度不足：至少 %d 字节（可用 openssl rand -hex 32 生成）", minJWTSecretBytes)
	}
	return nil
}

// AccessExpireDuration 解析 access token 有效期。
func (j JWT) AccessExpireDuration() (time.Duration, error) {
	return parseDuration("jwt.accessExpire", j.AccessExpire)
}

// RefreshExpireDuration 解析 refresh token 有效期。
func (j JWT) RefreshExpireDuration() (time.Duration, error) {
	return parseDuration("jwt.refreshExpire", j.RefreshExpire)
}

func parseDuration(key, value string) (time.Duration, error) {
	d, err := time.ParseDuration(value)
	if err != nil || d <= 0 {
		return 0, gerror.Newf("配置 %s 无效: %q（需为 time.ParseDuration 可解析的正时长，如 30m、168h）", key, value)
	}
	return d, nil
}
```

- [ ] **Step 6: 创建 `server/internal/config/config_test.go`**

```go
package config

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"
)

const testConfig = `
jwt:
  secret: "0123456789abcdef0123456789abcdef"
  accessExpire: "30m"
  refreshExpire: "168h"
  cookieName: "clavis_refresh_token"
  cookieSecure: false
redis:
  address: ""
cors:
  allowOrigins: "http://localhost:5777,http://127.0.0.1:5777"
app:
  syncApiOnStart: true
`

func setConfigContent(t *testing.T, content string) {
	t.Helper()
	adapter, ok := g.Cfg().GetAdapter().(*gcfg.AdapterFile)
	if !ok {
		t.Fatalf("unexpected config adapter type %T", g.Cfg().GetAdapter())
	}
	// 注：GoFrame v2.10 的 AdapterFile.SetContent 不返回 error；按语句调用可兼容不同版本签名。
	adapter.SetContent(content)
}

func TestLoad(t *testing.T) {
	setConfigContent(t, testConfig)
	cfg, err := Load(context.Background())
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.JWT.Secret != "0123456789abcdef0123456789abcdef" || cfg.JWT.CookieName != "clavis_refresh_token" {
		t.Fatalf("unexpected jwt config: %+v", cfg.JWT)
	}
	if cfg.CORS.AllowOrigins != "http://localhost:5777,http://127.0.0.1:5777" || !cfg.App.SyncApiOnStart {
		t.Fatalf("unexpected cors/app config: %+v %+v", cfg.CORS, cfg.App)
	}
	access, err := cfg.JWT.AccessExpireDuration()
	if err != nil || access != 30*time.Minute {
		t.Fatalf("access expire = %v, err = %v", access, err)
	}
	refresh, err := cfg.JWT.RefreshExpireDuration()
	if err != nil || refresh != 168*time.Hour {
		t.Fatalf("refresh expire = %v, err = %v", refresh, err)
	}
}

func TestLoadRejectsInvalidDuration(t *testing.T) {
	setConfigContent(t, strings.Replace(testConfig, `"30m"`, `"bad"`, 1))
	if _, err := Load(context.Background()); err == nil {
		t.Fatal("Load() want error for invalid duration, got nil")
	}
}

func TestLoadRejectsEmptySecret(t *testing.T) {
	setConfigContent(t, strings.Replace(testConfig, `"0123456789abcdef0123456789abcdef"`, `""`, 1))
	if _, err := Load(context.Background()); err == nil {
		t.Fatal("Load() want error for empty secret, got nil")
	}
}

func TestLoadRejectsPlaceholderSecret(t *testing.T) {
	setConfigContent(t, strings.Replace(testConfig, `"0123456789abcdef0123456789abcdef"`, `"change-me-in-production"`, 1))
	if _, err := Load(context.Background()); err == nil || !strings.Contains(err.Error(), "jwt.secret") {
		t.Fatalf("Load() error = %v, want jwt.secret placeholder rejection", err)
	}
}

func TestLoadRejectsShortSecret(t *testing.T) {
	setConfigContent(t, strings.Replace(testConfig, `"0123456789abcdef0123456789abcdef"`, `"short-secret"`, 1))
	if _, err := Load(context.Background()); err == nil || !strings.Contains(err.Error(), "jwt.secret") {
		t.Fatalf("Load() error = %v, want jwt.secret minimum length rejection", err)
	}
}
```

- [ ] **Step 7: 运行配置测试并提交**

```bash
cd /root/project/clavis/server
gofmt -w internal/config
go mod tidy
go test ./internal/config
```

Expected: `ok github.com/chang110/clavis/internal/config`。

```bash
cd /root/project/clavis && git add server/go.mod server/go.sum server/manifest/config/config.yaml server/hack/config.yaml server/.env.example server/internal/config && git commit -m "feat(server): bootstrap GoFrame module and typed config"
```

---

### Task 2: 错误码、统一响应结构与 Response 中间件

**Files:**
- Create: `server/internal/consts/code.go`
- Create: `server/internal/consts/consts.go`
- Test: `server/internal/consts/code_test.go`
- Create: `server/internal/model/response.go`
- Create: `server/internal/middleware/response.go`
- Create: `server/internal/middleware/helpers_test.go`
- Test: `server/internal/middleware/response_test.go`

- [ ] **Step 1: 创建 `server/internal/consts/code.go`**

```go
// Package consts 定义项目常量与错误码。
//
// 约定（详见 docs/architecture.md 与 docs/backend.md）：
//   - 错误码基于 gcode.New：0 成功；40000+ 参数/请求非法（HTTP 400）；40100 未认证（HTTP 401）；
//     40300 无权限（HTTP 403）；40400 资源不存在（HTTP 404）；50000 服务内部错误（HTTP 500）；1xxxx 业务错误（HTTP 200）。
//   - 新增错误码必须同步 docs/architecture.md 的错误码表。
//   - 错误码到 HTTP 状态的唯一映射是本文件 HTTPStatus，middleware.Response 只调用它。
package consts

import (
	"net/http"

	"github.com/gogf/gf/v2/errors/gcode"
)

var (
	CodeOK            = gcode.New(0, "ok", nil)
	CodeInvalidParam  = gcode.New(40000, "参数校验失败", nil)
	CodeUnauthorized  = gcode.New(40100, "未认证", nil)
	CodeForbidden     = gcode.New(40300, "无权限", nil)
	CodeNotFound      = gcode.New(40400, "资源不存在", nil)
	CodeInternalError = gcode.New(50000, "服务内部错误", nil)
)

// HTTPStatus 返回错误码对应的 HTTP 状态码。
func HTTPStatus(code int) int {
	switch {
	case code == 0:
		return http.StatusOK
	case code == CodeUnauthorized.Code():
		return http.StatusUnauthorized
	case code == CodeForbidden.Code():
		return http.StatusForbidden
	case code == CodeNotFound.Code():
		return http.StatusNotFound
	case code >= 40000 && code < 50000:
		return http.StatusBadRequest
	case code >= 50000:
		return http.StatusInternalServerError
	default:
		return http.StatusOK
	}
}
```

- [ ] **Step 2: 创建 `server/internal/consts/consts.go`**

```go
package consts

// RoleSuperAdmin 是绕过权限判定的内置角色 code。
const RoleSuperAdmin = "super_admin"
```

- [ ] **Step 3: 创建 `server/internal/consts/code_test.go`**

```go
package consts

import (
	"net/http"
	"testing"
)

func TestHTTPStatus(t *testing.T) {
	cases := []struct {
		code int
		want int
	}{
		{0, http.StatusOK},
		{10001, http.StatusOK},
		{40000, http.StatusBadRequest},
		{40100, http.StatusUnauthorized},
		{40300, http.StatusForbidden},
		{40400, http.StatusNotFound},
		{50000, http.StatusInternalServerError},
	}
	for _, c := range cases {
		if got := HTTPStatus(c.code); got != c.want {
			t.Errorf("HTTPStatus(%d) = %d, want %d", c.code, got, c.want)
		}
	}
}
```

- [ ] **Step 4: 创建 `server/internal/model/response.go`**

```go
package model

// Response 是所有业务接口的统一响应体（POST /auth/refresh 的纯字符串响应除外）。
// 约定（详见 docs/architecture.md）：code=0 成功；非 0 为错误码；message 为提示信息；data 为业务数据。
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}
```

- [ ] **Step 5: 创建 `server/internal/middleware/response.go`**

```go
// Package middleware 提供 Clavis 后端的 HTTP 中间件。
//
// 约定（详见 docs/architecture.md）：
//   - CORS → RequestLog → Response 全局挂载，Auth → Permission 仅在 /api/v1 已匹配路由上挂载；顺序固定。
//   - Response 统一包装 {code, message, data} 并按 consts.HTTPStatus 设置 HTTP 状态；错误响应 data 恒为 null，错误与非 200 状态优先于已写缓冲（如 panic recover 文本、handler 自写 5xx）。
//   - 5xx 对外只返回通用中文文案，完整错误写日志；业务 1xxxx 与 Clavis 4xxxx 保留对外消息（404/500 除外）。
//   - Auth 的免登录白名单只在 auth.go 维护；接口权限判定在 permission.go，super_admin 直接放行。
package middleware

import (
	"net/http"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/chang110/clavis/internal/consts"
	"github.com/chang110/clavis/internal/model"
)

// Response 返回统一响应包装中间件。
func Response() ghttp.HandlerFunc {
	return func(r *ghttp.Request) {
		r.Middleware.Next()

		var (
			err  = r.GetError()
			res  = r.GetHandlerResponse()
			code = consts.CodeOK
			msg  = "ok"
		)
		if err != nil {
			// 错误优先：panic recover 或 handler 已写入的临时文本都要丢弃，不能跳过统一包装；
			// 失败响应不携带 handler 的部分返回值，避免敏感数据泄露。
			code, msg = normalizeError(err)
			logRequestError(r, err, code)
			r.Response.ClearBuffer()
			r.Response.Status = consts.HTTPStatus(code.Code())
			r.Response.WriteJson(model.Response{Code: code.Code(), Message: msg})
			return
		}
		if status := r.Response.Status; status != 0 && status != http.StatusOK {
			// 框架层或 handler 自己写入的非 200 状态（未匹配路由、方法不允许、5xx 等）
			// 必须先于「原始响应跳过包装」处理，防止已写缓冲把 5xx 原样透出。
			code, msg = normalizeStatus(status)
			r.Response.ClearBuffer()
			r.Response.Status = consts.HTTPStatus(code.Code())
			r.Response.WriteJson(model.Response{Code: code.Code(), Message: msg})
			return
		}
		// handler 已自行写出 200 响应（如 /auth/refresh 返回纯字符串、/api.json、/swagger）时不再包装。
		if r.Response.BufferLength() > 0 {
			return
		}

		r.Response.ClearBuffer()
		r.Response.Status = consts.HTTPStatus(code.Code())
		r.Response.WriteJson(model.Response{Code: code.Code(), Message: msg, Data: res})
	}
}

// normalizeError 把 GoFrame/业务错误归一化为 Clavis 错误码与对外消息。
func normalizeError(err error) (gcode.Code, string) {
	code := gerror.Code(err)
	if code == nil {
		return consts.CodeInternalError, consts.CodeInternalError.Message()
	}
	switch code.Code() {
	case consts.CodeInvalidParam.Code():
		return consts.CodeInvalidParam, errorMessage(err, consts.CodeInvalidParam)
	case consts.CodeUnauthorized.Code():
		return consts.CodeUnauthorized, errorMessage(err, consts.CodeUnauthorized)
	case consts.CodeForbidden.Code():
		return consts.CodeForbidden, errorMessage(err, consts.CodeForbidden)
	case consts.CodeNotFound.Code():
		return consts.CodeNotFound, consts.CodeNotFound.Message()
	case consts.CodeInternalError.Code():
		return consts.CodeInternalError, consts.CodeInternalError.Message()
	}
	if code.Code() >= 10000 && code.Code() < 20000 {
		return code, errorMessage(err, code)
	}
	switch code {
	case gcode.CodeValidationFailed, gcode.CodeInvalidParameter:
		return consts.CodeInvalidParam, errorMessage(err, consts.CodeInvalidParam)
	case gcode.CodeNotFound:
		return consts.CodeNotFound, consts.CodeNotFound.Message()
	default:
		// 其余框架码（内部错误、数据库错误、未知码等）统一按 50000 处理，避免暴露内部细节。
		return consts.CodeInternalError, consts.CodeInternalError.Message()
	}
}

func errorMessage(err error, code gcode.Code) string {
	if msg := err.Error(); msg != "" {
		return msg
	}
	return code.Message()
}

func normalizeStatus(status int) (gcode.Code, string) {
	switch status {
	case http.StatusUnauthorized:
		return consts.CodeUnauthorized, consts.CodeUnauthorized.Message()
	case http.StatusForbidden:
		return consts.CodeForbidden, consts.CodeForbidden.Message()
	case http.StatusNotFound:
		return consts.CodeNotFound, consts.CodeNotFound.Message()
	default:
		if status >= http.StatusInternalServerError {
			return consts.CodeInternalError, consts.CodeInternalError.Message()
		}
		return consts.CodeInvalidParam, consts.CodeInvalidParam.Message()
	}
}

func logRequestError(r *ghttp.Request, err error, code gcode.Code) {
	if consts.HTTPStatus(code.Code()) >= http.StatusInternalServerError {
		g.Log().Errorf(r.Context(), "request failed: %+v", err)
		return
	}
	g.Log().Warningf(r.Context(), "request failed: %s", err.Error())
}
```

- [ ] **Step 6: 创建 `server/internal/middleware/helpers_test.go`（测试通用 helper，后续 Task 复用）**

```go
package middleware

import (
	"encoding/json"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/util/guid"
)

// startServer 启动一个随机端口的 ghttp 测试服务器，并返回 base URL。
func startServer(t *testing.T, setup func(s *ghttp.Server)) string {
	t.Helper()
	s := g.Server(guid.S())
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	addr := l.Addr().String()
	_ = l.Close()
	s.SetAddr(addr)
	s.SetDumpRouterMap(false)
	setup(s)
	s.Start()
	t.Cleanup(func() { s.Shutdown() })
	waitListening(t, addr)
	return "http://" + addr
}

func waitListening(t *testing.T, addr string) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		conn, err := net.DialTimeout("tcp", addr, 100*time.Millisecond)
		if err == nil {
			_ = conn.Close()
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("server %s not listening", addr)
}

type apiResponse struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func doRequest(t *testing.T, method, url, body string, header map[string]string) (int, []byte) {
	t.Helper()
	req, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range header {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, b
}

func decodeResponse(t *testing.T, body []byte) apiResponse {
	t.Helper()
	var res apiResponse
	if err := json.Unmarshal(body, &res); err != nil {
		t.Fatalf("decode response %q: %v", string(body), err)
	}
	return res
}
```

- [ ] **Step 7: 创建 `server/internal/middleware/response_test.go`**

```go
package middleware

import (
	"context"
	"net/http"
	"testing"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

type responseAPI struct{}

type okReq struct {
	g.Meta `path:"/ok" method:"get"`
}

type okRes struct {
	Name string `json:"name"`
}

func (c *responseAPI) OK(_ context.Context, _ *okReq) (*okRes, error) {
	return &okRes{Name: "clavis"}, nil
}

type bizReq struct {
	g.Meta `path:"/biz" method:"get"`
}

func (c *responseAPI) Biz(_ context.Context, _ *bizReq) (*okRes, error) {
	return nil, gerror.NewCode(gcode.New(10001, "用户名已存在", nil), "用户名已存在")
}

type failReq struct {
	g.Meta `path:"/fail" method:"get"`
}

func (c *responseAPI) Fail(_ context.Context, _ *failReq) (*okRes, error) {
	return nil, gerror.New("database down")
}

type validateReq struct {
	g.Meta `path:"/validate" method:"get"`
	Name   string `json:"name" v:"required#请填写名称"`
}

func (c *responseAPI) Validate(_ context.Context, req *validateReq) (*okRes, error) {
	return &okRes{Name: req.Name}, nil
}

func TestResponseMiddleware(t *testing.T) {
	base := startServer(t, func(s *ghttp.Server) {
		s.Use(Response())
		s.Group("/api/v1", func(group *ghttp.RouterGroup) {
			group.Bind(&responseAPI{})
		})
	})

	t.Run("success", func(t *testing.T) {
		status, body := doRequest(t, http.MethodGet, base+"/api/v1/ok", "", nil)
		if status != http.StatusOK {
			t.Fatalf("status = %d, body = %s", status, body)
		}
		res := decodeResponse(t, body)
		if res.Code != 0 || res.Message != "ok" || string(res.Data) != `{"name":"clavis"}` {
			t.Fatalf("unexpected response: code=%d message=%q data=%s", res.Code, res.Message, res.Data)
		}
	})

	t.Run("business error", func(t *testing.T) {
		status, body := doRequest(t, http.MethodGet, base+"/api/v1/biz", "", nil)
		if status != http.StatusOK {
			t.Fatalf("status = %d, body = %s", status, body)
		}
		res := decodeResponse(t, body)
		if res.Code != 10001 || res.Message != "用户名已存在" {
			t.Fatalf("unexpected response: %+v", res)
		}
	})

	t.Run("validation error", func(t *testing.T) {
		status, body := doRequest(t, http.MethodGet, base+"/api/v1/validate", "", nil)
		if status != http.StatusBadRequest {
			t.Fatalf("status = %d, body = %s", status, body)
		}
		res := decodeResponse(t, body)
		if res.Code != 40000 || res.Message == "" {
			t.Fatalf("unexpected response: %+v", res)
		}
	})

	t.Run("internal error", func(t *testing.T) {
		status, body := doRequest(t, http.MethodGet, base+"/api/v1/fail", "", nil)
		if status != http.StatusInternalServerError {
			t.Fatalf("status = %d, body = %s", status, body)
		}
		res := decodeResponse(t, body)
		if res.Code != 50000 {
			t.Fatalf("unexpected response: %+v", res)
		}
	})

	t.Run("raw response bypasses wrapping", func(t *testing.T) {
		rawBase := startServer(t, func(s *ghttp.Server) {
			s.Use(Response())
			s.BindHandler("/raw", func(r *ghttp.Request) {
				r.Response.Write("raw-token")
			})
		})
		status, body := doRequest(t, http.MethodGet, rawBase+"/raw", "", nil)
		if status != http.StatusOK || string(body) != "raw-token" {
			t.Fatalf("status = %d, body = %q", status, string(body))
		}
	})
}
```

- [ ] **Step 8: 运行测试并提交**

```bash
cd /root/project/clavis/server
gofmt -w internal/consts internal/model internal/middleware
go test ./internal/consts ./internal/middleware
```

Expected: 两个包均通过；`./internal/middleware` 中 5 个子测试全部 PASS。若 `s.Use`/`s.SetAddr` 在 v2.10.7 中签名不同，以 `go doc github.com/gogf/gf/v2/net/ghttp.Server` 为准调整测试 helper（不要改中间件业务逻辑）。

```bash
cd /root/project/clavis && git add server/internal/consts server/internal/model/response.go server/internal/middleware && git commit -m "feat(server): add error codes and unified response middleware"
```

---

### Task 3: JWT 包（access/refresh、类型校验、jti 黑名单）

**Files:**
- Create: `server/internal/pkg/jwt/jwt.go`
- Create: `server/internal/pkg/jwt/blacklist.go`
- Test: `server/internal/pkg/jwt/jwt_test.go`
- Modify: `server/go.mod` / `server/go.sum`

- [ ] **Step 1: 引入 JWT 依赖**

```bash
cd /root/project/clavis/server
go get github.com/golang-jwt/jwt/v5@latest
```

Expected: `go.mod` 增加 `github.com/golang-jwt/jwt/v5` 直接依赖（`go mod tidy` 后保留）。

- [ ] **Step 2: 创建 `server/internal/pkg/jwt/jwt.go`**

```go
// Package jwt 提供 Clavis 的 access/refresh 双 token 签发、校验与 jti 黑名单。
//
// 约定（详见 docs/architecture.md 的鉴权链路）：
//   - 算法固定 HS256，密钥来自配置 jwt.secret，有效期由配置 jwt.accessExpire / jwt.refreshExpire 注入。
//   - access token 通过 Authorization: Bearer 传递；refresh token 只放 HttpOnly Cookie（clavis_refresh_token）。
//   - Claims：uid、username、roles[]、typ(access|refresh)、iss、sub、jti、iat、exp；解析时必须校验 typ、签名与过期。
//   - 登出/轮换把 token 的 jti 写入黑名单（默认本地 gcache；配置 redis.address 时用 Redis），Auth 中间件必须检查。
package jwt

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	jwtlib "github.com/golang-jwt/jwt/v5"
	"github.com/gogf/gf/v2/util/guid"
)

const (
	TokenTypeAccess  = "access"
	TokenTypeRefresh = "refresh"
	issuer           = "clavis"
)

var (
	ErrInvalidToken   = errors.New("invalid token")
	ErrWrongTokenType = errors.New("wrong token type")
)

// Claims 是 access/refresh token 共用的载荷；typ 区分两类 token。
type Claims struct {
	Uid       int64    `json:"uid"`
	Username  string   `json:"username"`
	Roles     []string `json:"roles"`
	TokenType string   `json:"typ"`
	jwtlib.RegisteredClaims
}

// Manager 负责 token 的签发、解析与吊销。
type Manager struct {
	secret        []byte
	accessExpire  time.Duration
	refreshExpire time.Duration
	blacklist     Blacklist
}

// New 构建 Manager；blacklist 为 nil 时使用本地 gcache 黑名单。
func New(secret string, accessExpire, refreshExpire time.Duration, blacklist Blacklist) (*Manager, error) {
	if secret == "" {
		return nil, errors.New("jwt secret is empty")
	}
	if accessExpire <= 0 || refreshExpire <= 0 {
		return nil, errors.New("jwt expire must be positive")
	}
	if blacklist == nil {
		blacklist = NewMemoryBlacklist()
	}
	return &Manager{
		secret:        []byte(secret),
		accessExpire:  accessExpire,
		refreshExpire: refreshExpire,
		blacklist:     blacklist,
	}, nil
}

// GenerateAccessToken 签发 access token。
func (m *Manager) GenerateAccessToken(uid int64, username string, roles []string) (string, error) {
	return m.generate(uid, username, roles, TokenTypeAccess, m.accessExpire)
}

// GenerateRefreshToken 签发 refresh token。
func (m *Manager) GenerateRefreshToken(uid int64, username string, roles []string) (string, error) {
	return m.generate(uid, username, roles, TokenTypeRefresh, m.refreshExpire)
}

func (m *Manager) generate(uid int64, username string, roles []string, typ string, d time.Duration) (string, error) {
	now := time.Now()
	claims := &Claims{
		Uid:       uid,
		Username:  username,
		Roles:     roles,
		TokenType: typ,
		RegisteredClaims: jwtlib.RegisteredClaims{
			Issuer:    issuer,
			Subject:   strconv.FormatInt(uid, 10),
			ID:        guid.S(),
			IssuedAt:  jwtlib.NewNumericDate(now),
			ExpiresAt: jwtlib.NewNumericDate(now.Add(d)),
		},
	}
	return jwtlib.NewWithClaims(jwtlib.SigningMethodHS256, claims).SignedString(m.secret)
}

// ParseAccessToken 校验并解析 access token。
func (m *Manager) ParseAccessToken(tokenStr string) (*Claims, error) {
	return m.parse(tokenStr, TokenTypeAccess)
}

// ParseRefreshToken 校验并解析 refresh token。
func (m *Manager) ParseRefreshToken(tokenStr string) (*Claims, error) {
	return m.parse(tokenStr, TokenTypeRefresh)
}

func (m *Manager) parse(tokenStr, expectedType string) (*Claims, error) {
	claims := &Claims{}
	token, err := jwtlib.ParseWithClaims(tokenStr, claims, func(t *jwtlib.Token) (interface{}, error) {
		if t.Method.Alg() != jwtlib.SigningMethodHS256.Alg() {
			return nil, fmt.Errorf("%w: unexpected signing method %s", ErrInvalidToken, t.Method.Alg())
		}
		return m.secret, nil
	},
		jwtlib.WithValidMethods([]string{jwtlib.SigningMethodHS256.Alg()}),
		jwtlib.WithExpirationRequired(),
		jwtlib.WithIssuer(issuer),
	)
	if err != nil || token == nil || !token.Valid {
		return nil, fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}
	if expectedType != "" && claims.TokenType != expectedType {
		return nil, ErrWrongTokenType
	}
	return claims, nil
}

// RevokeToken 将 token 的 jti 写入黑名单，TTL 为剩余有效期；已过期或无效 token 返回错误。
func (m *Manager) RevokeToken(ctx context.Context, tokenStr string) error {
	claims, err := m.parse(tokenStr, "")
	if err != nil {
		return err
	}
	if claims.ExpiresAt == nil {
		return nil
	}
	ttl := time.Until(claims.ExpiresAt.Time)
	if ttl <= 0 {
		return nil
	}
	return m.blacklist.Set(ctx, claims.ID, ttl)
}

// IsRevoked 查询 jti 是否已在黑名单中；jti 为空视为已失效。
func (m *Manager) IsRevoked(ctx context.Context, jti string) (bool, error) {
	if jti == "" {
		return true, nil
	}
	return m.blacklist.Has(ctx, jti)
}
```

- [ ] **Step 3: 创建 `server/internal/pkg/jwt/blacklist.go`**

```go
package jwt

import (
	"context"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gredis"
	"github.com/gogf/gf/v2/os/gcache"
)

const blacklistKeyPrefix = "clavis:jwt:blacklist:"

// Blacklist 是 jti 黑名单存储抽象；ttl 为剩余有效期。
type Blacklist interface {
	Set(ctx context.Context, jti string, ttl time.Duration) error
	Has(ctx context.Context, jti string) (bool, error)
}

type memoryBlacklist struct {
	cache *gcache.Cache
}

// NewMemoryBlacklist 返回基于本地 gcache 的黑名单（进程内，重启清空）。
func NewMemoryBlacklist() Blacklist {
	return &memoryBlacklist{cache: gcache.New()}
}

func (b *memoryBlacklist) Set(ctx context.Context, jti string, ttl time.Duration) error {
	if ttl <= 0 {
		return nil
	}
	return b.cache.Set(ctx, blacklistKeyPrefix+jti, 1, ttl)
}

func (b *memoryBlacklist) Has(ctx context.Context, jti string) (bool, error) {
	v, err := b.cache.Get(ctx, blacklistKeyPrefix+jti)
	if err != nil {
		return false, err
	}
	if v == nil {
		return false, nil
	}
	return !v.IsNil(), nil
}

// NewBlacklist 按配置选择黑名单实现：redisAddress 为空用本地 gcache，否则用 Redis。
func NewBlacklist(redisAddress string) (Blacklist, error) {
	addr := strings.TrimSpace(redisAddress)
	if addr == "" {
		return NewMemoryBlacklist(), nil
	}
	client, err := gredis.New(&gredis.Config{Address: addr})
	if err != nil {
		return nil, err
	}
	return &redisBlacklist{client: client}, nil
}

type redisBlacklist struct {
	client *gredis.Redis
}

func (b *redisBlacklist) Set(ctx context.Context, jti string, ttl time.Duration) error {
	if ttl <= 0 {
		return nil
	}
	// 注：ttl 为剩余有效期；若当前 GoFrame 版本 SetEX 的参数类型不同，按 go doc 调整本行即可。
	return b.client.SetEX(ctx, blacklistKeyPrefix+jti, "1", int64(ttl.Seconds()))
}

func (b *redisBlacklist) Has(ctx context.Context, jti string) (bool, error) {
	n, err := b.client.Exists(ctx, blacklistKeyPrefix+jti)
	if err != nil {
		return false, err
	}
	return n > 0, nil
}
```

- [ ] **Step 4: 创建 `server/internal/pkg/jwt/jwt_test.go`**

```go
package jwt

import (
	"context"
	"errors"
	"testing"
	"time"
)

func newTestManager(t *testing.T, accessExpire, refreshExpire time.Duration) *Manager {
	t.Helper()
	m, err := New("test-secret", accessExpire, refreshExpire, NewMemoryBlacklist())
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	return m
}

func TestGenerateAndParse(t *testing.T) {
	m := newTestManager(t, time.Minute, time.Hour)
	access, err := m.GenerateAccessToken(7, "alice", []string{"admin"})
	if err != nil {
		t.Fatalf("GenerateAccessToken: %v", err)
	}
	refresh, err := m.GenerateRefreshToken(7, "alice", []string{"admin"})
	if err != nil {
		t.Fatalf("GenerateRefreshToken: %v", err)
	}
	claims, err := m.ParseAccessToken(access)
	if err != nil {
		t.Fatalf("ParseAccessToken: %v", err)
	}
	if claims.Uid != 7 || claims.Username != "alice" || len(claims.Roles) != 1 || claims.Roles[0] != "admin" || claims.ID == "" {
		t.Fatalf("unexpected access claims: %+v", claims)
	}
	if claims.Issuer != "clavis" || claims.Subject != "7" || claims.ExpiresAt == nil {
		t.Fatalf("unexpected registered claims: %+v", claims.RegisteredClaims)
	}
	if _, err := m.ParseRefreshToken(refresh); err != nil {
		t.Fatalf("ParseRefreshToken: %v", err)
	}
	if _, err := m.ParseAccessToken(refresh); !errors.Is(err, ErrWrongTokenType) {
		t.Fatalf("ParseAccessToken(refresh) err = %v, want ErrWrongTokenType", err)
	}
	if _, err := m.ParseRefreshToken(access); !errors.Is(err, ErrWrongTokenType) {
		t.Fatalf("ParseRefreshToken(access) err = %v, want ErrWrongTokenType", err)
	}
	other := newTestManager(t, time.Minute, time.Hour)
	if _, err := other.ParseAccessToken(access); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("wrong secret err = %v, want ErrInvalidToken", err)
	}
}

func TestRevokeToken(t *testing.T) {
	m := newTestManager(t, time.Minute, time.Hour)
	ctx := context.Background()
	token, err := m.GenerateAccessToken(1, "bob", []string{"user"})
	if err != nil {
		t.Fatal(err)
	}
	claims, err := m.ParseAccessToken(token)
	if err != nil {
		t.Fatal(err)
	}
	if revoked, err := m.IsRevoked(ctx, claims.ID); err != nil || revoked {
		t.Fatalf("before revoke revoked=%v err=%v", revoked, err)
	}
	if err := m.RevokeToken(ctx, token); err != nil {
		t.Fatalf("RevokeToken: %v", err)
	}
	if revoked, err := m.IsRevoked(ctx, claims.ID); err != nil || !revoked {
		t.Fatalf("after revoke revoked=%v err=%v", revoked, err)
	}
}

func TestExpiredTokenRejected(t *testing.T) {
	m := newTestManager(t, time.Millisecond, time.Hour)
	token, err := m.GenerateAccessToken(1, "bob", nil)
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(10 * time.Millisecond)
	if _, err := m.ParseAccessToken(token); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("expired token err = %v, want ErrInvalidToken", err)
	}
}

func TestNewValidation(t *testing.T) {
	if _, err := New("", time.Minute, time.Hour, nil); err == nil {
		t.Fatal("empty secret want error")
	}
	if _, err := New("secret", 0, time.Hour, nil); err == nil {
		t.Fatal("non-positive access expire want error")
	}
	if _, err := New("secret", time.Minute, -time.Second, nil); err == nil {
		t.Fatal("negative refresh expire want error")
	}
}
```

- [ ] **Step 5: 运行测试并提交**

```bash
cd /root/project/clavis/server
gofmt -w internal/pkg/jwt
go mod tidy
go test ./internal/pkg/jwt
```

Expected: `ok github.com/chang110/clavis/internal/pkg/jwt`。若 `gredis`/`gcache` 的 v2.10.7 方法签名与上面不同，运行 `go doc github.com/gogf/gf/v2/os/gcache.Cache.Set`、`go doc github.com/gogf/gf/v2/database/gredis.Redis.SetEX` 核对后只调整 `blacklist.go`。

```bash
cd /root/project/clavis && git add server/go.mod server/go.sum server/internal/pkg/jwt && git commit -m "feat(server): add JWT token manager and blacklist"
```

---

### Task 4: 数据库 DDL（MySQL + SQLite）与嵌入包

**Files:**
- Create: `server/manifest/sql/mysql.sql`
- Create: `server/manifest/sql/sqlite.sql`
- Create: `server/manifest/sql/embed.go`
- Test: `server/manifest/sql/embed_test.go`

- [ ] **Step 1: 创建 `server/manifest/sql/mysql.sql`（10 张表，幂等，只有 DDL）**

```sql
-- 约定（详见 docs/database.md）：
-- - 本文件只放建表 DDL；种子数据在 server/internal/bootstrap/seed（不要在此写 INSERT）。
-- - 与 sqlite.sql 必须同步修改（表/字段/唯一约束/索引语义一致）；修改后执行 `cd server && go run main.go db:init && gf gen dao`。
-- - 所有语句必须幂等（CREATE TABLE IF NOT EXISTS）；表名统一 cl_ 前缀；字段 snake_case；status 1 启用/0 禁用。

CREATE TABLE IF NOT EXISTS `cl_user` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `username` VARCHAR(64) NOT NULL COMMENT '用户名（唯一）',
  `password` VARCHAR(255) NOT NULL COMMENT 'bcrypt 密码哈希',
  `nickname` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '昵称',
  `avatar` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '头像地址',
  `email` VARCHAR(128) NOT NULL DEFAULT '' COMMENT '邮箱',
  `phone` VARCHAR(32) NOT NULL DEFAULT '' COMMENT '手机号',
  `status` TINYINT NOT NULL DEFAULT 1 COMMENT '状态：1 启用 / 0 禁用',
  `remark` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '备注',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` DATETIME DEFAULT NULL COMMENT '软删除时间（NULL 未删除）',
  PRIMARY KEY (`id`),
  CONSTRAINT `uk_cl_user_username` UNIQUE (`username`),
  KEY `idx_cl_user_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='用户';

CREATE TABLE IF NOT EXISTS `cl_role` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `code` VARCHAR(64) NOT NULL COMMENT '角色编码（唯一，如 super_admin）',
  `name` VARCHAR(64) NOT NULL COMMENT '角色名称',
  `sort` INT NOT NULL DEFAULT 0 COMMENT '排序',
  `status` TINYINT NOT NULL DEFAULT 1 COMMENT '状态：1 启用 / 0 禁用',
  `remark` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '备注',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  CONSTRAINT `uk_cl_role_code` UNIQUE (`code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='角色';

CREATE TABLE IF NOT EXISTS `cl_user_role` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `user_id` BIGINT NOT NULL COMMENT '用户 ID',
  `role_id` BIGINT NOT NULL COMMENT '角色 ID',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`id`),
  CONSTRAINT `uk_cl_user_role` UNIQUE (`user_id`, `role_id`),
  KEY `idx_cl_user_role_role_id` (`role_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='用户-角色关联';

CREATE TABLE IF NOT EXISTS `cl_menu` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `parent_id` BIGINT NOT NULL DEFAULT 0 COMMENT '父节点 ID，0 为根',
  `type` VARCHAR(16) NOT NULL DEFAULT 'menu' COMMENT '类型：catalog / menu / button',
  `name` VARCHAR(64) NOT NULL COMMENT '路由名（唯一）',
  `path` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '路由路径',
  `component` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '页面组件路径',
  `redirect` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '重定向路径',
  `icon` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '图标',
  `order_no` INT NOT NULL DEFAULT 0 COMMENT '排序',
  `permission` VARCHAR(128) NOT NULL DEFAULT '' COMMENT '权限码 模块:资源:动作',
  `status` TINYINT NOT NULL DEFAULT 1 COMMENT '状态：1 启用 / 0 禁用',
  `hidden` TINYINT NOT NULL DEFAULT 0 COMMENT '是否隐藏菜单',
  `keep_alive` TINYINT NOT NULL DEFAULT 0 COMMENT '是否缓存页面',
  `affix_tab` TINYINT NOT NULL DEFAULT 0 COMMENT '是否固定标签页',
  `forbidden_visible` TINYINT NOT NULL DEFAULT 0 COMMENT '无权限时是否可见',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  CONSTRAINT `uk_cl_menu_name` UNIQUE (`name`),
  KEY `idx_cl_menu_parent_id` (`parent_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='菜单/按钮';

CREATE TABLE IF NOT EXISTS `cl_role_menu` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `role_id` BIGINT NOT NULL COMMENT '角色 ID',
  `menu_id` BIGINT NOT NULL COMMENT '菜单 ID',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`id`),
  CONSTRAINT `uk_cl_role_menu` UNIQUE (`role_id`, `menu_id`),
  KEY `idx_cl_role_menu_menu_id` (`menu_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='角色-菜单关联';

CREATE TABLE IF NOT EXISTS `cl_api` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `name` VARCHAR(128) NOT NULL COMMENT '接口名称',
  `method` VARCHAR(16) NOT NULL COMMENT 'HTTP 方法',
  `path` VARCHAR(255) NOT NULL COMMENT '路由模板，如 /api/v1/system/users/{id}',
  `group` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '接口分组',
  `remark` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '备注',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  CONSTRAINT `uk_cl_api_method_path` UNIQUE (`method`, `path`),
  KEY `idx_cl_api_group` (`group`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='API 权限记录';

CREATE TABLE IF NOT EXISTS `cl_role_api` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `role_id` BIGINT NOT NULL COMMENT '角色 ID',
  `api_id` BIGINT NOT NULL COMMENT 'API ID',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`id`),
  CONSTRAINT `uk_cl_role_api` UNIQUE (`role_id`, `api_id`),
  KEY `idx_cl_role_api_api_id` (`api_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='角色-API 关联';

CREATE TABLE IF NOT EXISTS `cl_dict_type` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `code` VARCHAR(64) NOT NULL COMMENT '字典编码（唯一）',
  `name` VARCHAR(64) NOT NULL COMMENT '字典名称',
  `status` TINYINT NOT NULL DEFAULT 1 COMMENT '状态：1 启用 / 0 禁用',
  `remark` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '备注',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  CONSTRAINT `uk_cl_dict_type_code` UNIQUE (`code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='字典类型';

CREATE TABLE IF NOT EXISTS `cl_dict_data` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `type_code` VARCHAR(64) NOT NULL COMMENT '字典类型编码',
  `label` VARCHAR(128) NOT NULL COMMENT '显示标签',
  `value` VARCHAR(128) NOT NULL COMMENT '字典值',
  `sort` INT NOT NULL DEFAULT 0 COMMENT '排序',
  `status` TINYINT NOT NULL DEFAULT 1 COMMENT '状态：1 启用 / 0 禁用',
  `remark` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '备注',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  CONSTRAINT `uk_cl_dict_data_type_value` UNIQUE (`type_code`, `value`),
  KEY `idx_cl_dict_data_type_code` (`type_code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='字典数据';

CREATE TABLE IF NOT EXISTS `cl_example_article` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `title` VARCHAR(255) NOT NULL COMMENT '标题',
  `category` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '分类',
  `status` TINYINT NOT NULL DEFAULT 1 COMMENT '状态：1 启用 / 0 禁用',
  `author` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '作者',
  `content` TEXT NOT NULL COMMENT '正文',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` DATETIME DEFAULT NULL COMMENT '软删除时间（NULL 未删除）',
  PRIMARY KEY (`id`),
  KEY `idx_cl_example_article_category` (`category`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='示例文章';
```

- [ ] **Step 2: 创建 `server/manifest/sql/sqlite.sql`（与 mysql.sql 语义一致，幂等）**

```sql
-- 约定（详见 docs/database.md）：
-- - 本文件只放建表 DDL；种子数据在 server/internal/bootstrap/seed（不要在此写 INSERT）。
-- - 与 mysql.sql 必须同步修改（表/字段/唯一约束/索引语义一致）；修改后执行 `cd server && go run main.go db:init && gf gen dao`。
-- - SQLite 的索引需单独 CREATE INDEX IF NOT EXISTS；唯一约束用命名的 UNIQUE 约束；表结构必须幂等。

CREATE TABLE IF NOT EXISTS cl_user (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  username VARCHAR(64) NOT NULL,
  password VARCHAR(255) NOT NULL,
  nickname VARCHAR(64) NOT NULL DEFAULT '',
  avatar VARCHAR(255) NOT NULL DEFAULT '',
  email VARCHAR(128) NOT NULL DEFAULT '',
  phone VARCHAR(32) NOT NULL DEFAULT '',
  status INTEGER NOT NULL DEFAULT 1,
  remark VARCHAR(255) NOT NULL DEFAULT '',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  deleted_at DATETIME DEFAULT NULL,
  CONSTRAINT uk_cl_user_username UNIQUE (username)
);
CREATE INDEX IF NOT EXISTS idx_cl_user_status ON cl_user (status);

CREATE TABLE IF NOT EXISTS cl_role (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  code VARCHAR(64) NOT NULL,
  name VARCHAR(64) NOT NULL,
  sort INTEGER NOT NULL DEFAULT 0,
  status INTEGER NOT NULL DEFAULT 1,
  remark VARCHAR(255) NOT NULL DEFAULT '',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT uk_cl_role_code UNIQUE (code)
);

CREATE TABLE IF NOT EXISTS cl_user_role (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  user_id BIGINT NOT NULL,
  role_id BIGINT NOT NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT uk_cl_user_role UNIQUE (user_id, role_id)
);
CREATE INDEX IF NOT EXISTS idx_cl_user_role_role_id ON cl_user_role (role_id);

CREATE TABLE IF NOT EXISTS cl_menu (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  parent_id BIGINT NOT NULL DEFAULT 0,
  type VARCHAR(16) NOT NULL DEFAULT 'menu',
  name VARCHAR(64) NOT NULL,
  path VARCHAR(255) NOT NULL DEFAULT '',
  component VARCHAR(255) NOT NULL DEFAULT '',
  redirect VARCHAR(255) NOT NULL DEFAULT '',
  icon VARCHAR(64) NOT NULL DEFAULT '',
  order_no INTEGER NOT NULL DEFAULT 0,
  permission VARCHAR(128) NOT NULL DEFAULT '',
  status INTEGER NOT NULL DEFAULT 1,
  hidden INTEGER NOT NULL DEFAULT 0,
  keep_alive INTEGER NOT NULL DEFAULT 0,
  affix_tab INTEGER NOT NULL DEFAULT 0,
  forbidden_visible INTEGER NOT NULL DEFAULT 0,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT uk_cl_menu_name UNIQUE (name)
);
CREATE INDEX IF NOT EXISTS idx_cl_menu_parent_id ON cl_menu (parent_id);

CREATE TABLE IF NOT EXISTS cl_role_menu (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  role_id BIGINT NOT NULL,
  menu_id BIGINT NOT NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT uk_cl_role_menu UNIQUE (role_id, menu_id)
);
CREATE INDEX IF NOT EXISTS idx_cl_role_menu_menu_id ON cl_role_menu (menu_id);

CREATE TABLE IF NOT EXISTS cl_api (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name VARCHAR(128) NOT NULL,
  method VARCHAR(16) NOT NULL,
  path VARCHAR(255) NOT NULL,
  "group" VARCHAR(64) NOT NULL DEFAULT '',
  remark VARCHAR(255) NOT NULL DEFAULT '',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT uk_cl_api_method_path UNIQUE (method, path)
);
CREATE INDEX IF NOT EXISTS idx_cl_api_group ON cl_api ("group");

CREATE TABLE IF NOT EXISTS cl_role_api (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  role_id BIGINT NOT NULL,
  api_id BIGINT NOT NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT uk_cl_role_api UNIQUE (role_id, api_id)
);
CREATE INDEX IF NOT EXISTS idx_cl_role_api_api_id ON cl_role_api (api_id);

CREATE TABLE IF NOT EXISTS cl_dict_type (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  code VARCHAR(64) NOT NULL,
  name VARCHAR(64) NOT NULL,
  status INTEGER NOT NULL DEFAULT 1,
  remark VARCHAR(255) NOT NULL DEFAULT '',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT uk_cl_dict_type_code UNIQUE (code)
);

CREATE TABLE IF NOT EXISTS cl_dict_data (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  type_code VARCHAR(64) NOT NULL,
  label VARCHAR(128) NOT NULL,
  value VARCHAR(128) NOT NULL,
  sort INTEGER NOT NULL DEFAULT 0,
  status INTEGER NOT NULL DEFAULT 1,
  remark VARCHAR(255) NOT NULL DEFAULT '',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT uk_cl_dict_data_type_value UNIQUE (type_code, value)
);
CREATE INDEX IF NOT EXISTS idx_cl_dict_data_type_code ON cl_dict_data (type_code);

CREATE TABLE IF NOT EXISTS cl_example_article (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  title VARCHAR(255) NOT NULL,
  category VARCHAR(64) NOT NULL DEFAULT '',
  status INTEGER NOT NULL DEFAULT 1,
  author VARCHAR(64) NOT NULL DEFAULT '',
  content TEXT NOT NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  deleted_at DATETIME DEFAULT NULL
);
CREATE INDEX IF NOT EXISTS idx_cl_example_article_category ON cl_example_article (category);
```

- [ ] **Step 3: 创建 `server/manifest/sql/embed.go`**

```go
// Package sqlfs 将初始化 DDL 嵌入二进制，保证 db:init 不依赖运行时工作目录。
//
// 约定（详见 docs/database.md）：
//   - 只做嵌入，不写逻辑；修改 mysql.sql / sqlite.sql 后无需改本文件。
//   - DDL 只含建表语句；种子数据在 internal/bootstrap/seed。
package sqlfs

import (
	"embed"
	"fmt"
)

//go:embed mysql.sql sqlite.sql
var Files embed.FS

// Get 按驱动名返回对应 DDL 文件内容（driver 为 mysql 或 sqlite）。
func Get(driver string) ([]byte, error) {
	switch driver {
	case "mysql", "sqlite":
		return Files.ReadFile(driver + ".sql")
	default:
		return nil, fmt.Errorf("unsupported database driver: %s", driver)
	}
}
```

- [ ] **Step 4: 创建 `server/manifest/sql/embed_test.go`**

```go
package sqlfs

import (
	"strings"
	"testing"
)

func TestGetDDL(t *testing.T) {
	for _, driver := range []string{"mysql", "sqlite"} {
		content, err := Get(driver)
		if err != nil {
			t.Fatalf("Get(%s) error = %v", driver, err)
		}
		text := string(content)
		if got := strings.Count(text, "CREATE TABLE IF NOT EXISTS"); got != 10 {
			t.Errorf("%s DDL tables = %d, want 10", driver, got)
		}
		if strings.Contains(strings.ToUpper(text), "INSERT INTO") {
			t.Errorf("%s DDL must not contain seed INSERT statements", driver)
		}
	}
	if _, err := Get("postgres"); err == nil {
		t.Fatal("Get(postgres) want error, got nil")
	}
}
```

- [ ] **Step 5: 运行测试并提交**

```bash
cd /root/project/clavis/server
gofmt -w manifest/sql
go test ./manifest/sql
```

Expected: `ok github.com/chang110/clavis/manifest/sql`。

```bash
cd /root/project/clavis && git add server/manifest/sql && git commit -m "feat(server): add mysql and sqlite DDL with embedded filesystem"
```

---

### Task 5: Go 种子框架与 db:init 初始化逻辑

**Files:**
- Create: `server/internal/bootstrap/seed/seed.go`
- Test: `server/internal/bootstrap/seed/seed_test.go`
- Create: `server/internal/bootstrap/dbinit/split.go`
- Create: `server/internal/bootstrap/dbinit/dbinit.go`
- Test: `server/internal/bootstrap/dbinit/dbinit_test.go`
- Modify: `scripts/check-docs.mjs`（seed 目录尚无权限码时跳过权限码双向比对）

- [ ] **Step 1: 创建 `server/internal/bootstrap/seed/seed.go`**

```go
// Package seed 提供 db:init 使用的模块化、幂等种子数据框架。
//
// 约定（详见 docs/database.md 与 docs/extension.md）：
//   - 每个模块一个 seed_<module>.go 文件，导出 Seed<Module>(ctx context.Context) error（如 SeedSystem）；
//     在下方 All 有序清单登记 {Name: "system", Seed: SeedSystem}，db:init 按清单顺序执行。
//   - 所有 seed 必须幂等：按唯一键（code / name / method+path / username）判断是否已存在，存在则跳过；
//     禁止依赖固定自增 ID，父子关系用 name/code 查询得到真实 ID。
//   - seed 只写业务初始数据（角色、菜单、按钮权限、字典、示例数据）；表结构在 manifest/sql；
//     seed_<module>.go 中出现的权限码必须同步 docs/permissions.md。
//   - 阶段 2 的 All 为空；阶段 3 起在 All 中登记模块种子。
package seed

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
)

// Module 是一个可执行的模块种子。
type Module struct {
	Name string
	Seed func(ctx context.Context) error
}

// All 是有序的模块种子清单；db:init 按顺序执行，遇错停止。
var All = []Module{}

// Run 依次执行 All 中的种子；任一失败立即返回并包装模块名。重复执行必须无副作用（各 seed 负责幂等）。
func Run(ctx context.Context) error {
	for _, m := range All {
		if m.Seed == nil {
			continue
		}
		if err := m.Seed(ctx); err != nil {
			return gerror.Wrapf(err, "执行种子模块 %s 失败", m.Name)
		}
	}
	return nil
}
```

- [ ] **Step 2: 创建 `server/internal/bootstrap/seed/seed_test.go`**

```go
package seed

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestRunOrderedAndStopsOnError(t *testing.T) {
	old := All
	defer func() { All = old }()

	var order []string
	All = []Module{
		{Name: "a", Seed: func(context.Context) error { order = append(order, "a"); return nil }},
		{Name: "b", Seed: func(context.Context) error { order = append(order, "b"); return errors.New("boom") }},
		{Name: "c", Seed: func(context.Context) error { order = append(order, "c"); return nil }},
	}
	err := Run(context.Background())
	if err == nil || !strings.Contains(err.Error(), "b") {
		t.Fatalf("Run() error = %v, want error containing module b", err)
	}
	if strings.Join(order, ",") != "a,b" {
		t.Fatalf("seed order = %v, want [a b]", order)
	}
}

func TestRunEmpty(t *testing.T) {
	old := All
	defer func() { All = old }()
	All = nil
	if err := Run(context.Background()); err != nil {
		t.Fatalf("Run() error = %v", err)
	}
}
```

- [ ] **Step 3: 创建 `server/internal/bootstrap/dbinit/split.go`**

```go
package dbinit

import "strings"

// SplitStatements 把 DDL 文本按行尾分号拆分为可逐条执行的语句；忽略空行与 -- 行注释。
// 约定：DDL 文件中不在语句内部出现分号（当前所有建表/建索引语句满足）。
func SplitStatements(script string) []string {
	var (
		stmts []string
		buf   strings.Builder
	)
	for _, line := range strings.Split(script, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "--") {
			continue
		}
		buf.WriteString(line)
		buf.WriteByte('\n')
		if strings.HasSuffix(trimmed, ";") {
			stmt := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(buf.String()), ";"))
			if stmt != "" {
				stmts = append(stmts, stmt)
			}
			buf.Reset()
		}
	}
	if rest := strings.TrimSpace(buf.String()); rest != "" {
		stmts = append(stmts, rest)
	}
	return stmts
}
```

- [ ] **Step 4: 创建 `server/internal/bootstrap/dbinit/dbinit.go`**

```go
// Package dbinit 实现 db:init 的数据库初始化：按当前数据库驱动执行 DDL，再运行模块种子。
//
// 约定（详见 docs/database.md 与 docs/development.md）：
//   - DDL 来源是嵌入的 manifest/sql/<driver>.sql（sqlfs）；只支持 mysql / sqlite（由 database.default.link 前缀判断）。
//   - 执行顺序：DDL 全部语句 → seed.Run(ctx)。DDL 的 CREATE TABLE IF NOT EXISTS 与 seed 幂等保证可重复执行。
//   - 失败必须返回错误并由命令非零退出；MySQL DDL 会自动提交，无法整体回滚，修复后幂等重跑即可。
//   - 业务模块种子不写在这里：在 internal/bootstrap/seed/seed_<module>.go 定义并登记到 seed.All。
package dbinit

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	"github.com/chang110/clavis/internal/bootstrap/seed"
	sqlfs "github.com/chang110/clavis/manifest/sql"
)

// Run 执行当前驱动对应的 DDL，然后按顺序执行所有已登记的种子模块。
func Run(ctx context.Context) error {
	driver, err := driverName(ctx)
	if err != nil {
		return err
	}
	content, err := sqlfs.Get(driver)
	if err != nil {
		return gerror.Wrap(err, "读取 DDL 失败")
	}
	stmts := SplitStatements(string(content))
	for i, stmt := range stmts {
		if _, err := g.DB().Exec(ctx, stmt); err != nil {
			return gerror.Wrapf(err, "执行 %s DDL 第 %d 条失败", driver, i+1)
		}
	}
	g.Log().Infof(ctx, "DDL 执行完成：driver=%s statements=%d", driver, len(stmts))
	return seed.Run(ctx)
}

func driverName(ctx context.Context) (string, error) {
	v, err := g.Cfg().Get(ctx, "database.default.link")
	if err != nil {
		return "", gerror.Wrap(err, "读取 database.default.link 失败")
	}
	link := strings.TrimSpace(v.String())
	driver := strings.ToLower(strings.TrimSpace(strings.SplitN(link, ":", 2)[0]))
	switch driver {
	case "mysql", "sqlite":
		return driver, nil
	default:
		return "", gerror.Newf("不支持的数据库驱动 %q（database.default.link 需以 mysql: 或 sqlite: 开头）", driver)
	}
}
```

- [ ] **Step 5: 创建 `server/internal/bootstrap/dbinit/dbinit_test.go`**

```go
package dbinit

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"

	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"
)

func setupSQLite(t *testing.T) context.Context {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "clavis-test.db")
	adapter, ok := g.Cfg().GetAdapter().(*gcfg.AdapterFile)
	if !ok {
		t.Fatalf("unexpected config adapter type %T", g.Cfg().GetAdapter())
	}
	content := fmt.Sprintf("database:\n  default:\n    link: \"sqlite::@file(%s)\"\n", filepath.ToSlash(dbPath))
	// 注：GoFrame v2.10 的 AdapterFile.SetContent 不返回 error；按语句调用可兼容不同版本签名。
	adapter.SetContent(content)
	return context.Background()
}

func TestRunTwiceIsIdempotent(t *testing.T) {
	ctx := setupSQLite(t)
	if err := Run(ctx); err != nil {
		t.Fatalf("first Run error = %v", err)
	}
	if err := Run(ctx); err != nil {
		t.Fatalf("second Run error = %v", err)
	}
	rows, err := g.DB().GetAll(ctx, "SELECT name FROM sqlite_master WHERE type = 'table' AND name LIKE 'cl_%' ORDER BY name")
	if err != nil {
		t.Fatalf("list tables: %v", err)
	}
	if len(rows) != 10 {
		t.Fatalf("cl_* tables = %d, want 10 (%v)", len(rows), rows)
	}
}

func TestSplitStatements(t *testing.T) {
	script := "-- comment\nCREATE TABLE a (id INT);\n\nCREATE INDEX IF NOT EXISTS idx_a ON a (id);\n"
	stmts := SplitStatements(script)
	if len(stmts) != 2 {
		t.Fatalf("statements = %d, want 2: %v", len(stmts), stmts)
	}
	if stmts[0] != "CREATE TABLE a (id INT)" || stmts[1] != "CREATE INDEX IF NOT EXISTS idx_a ON a (id)" {
		t.Fatalf("unexpected statements: %q", stmts)
	}
}

func TestUnsupportedDriver(t *testing.T) {
	adapter, ok := g.Cfg().GetAdapter().(*gcfg.AdapterFile)
	if !ok {
		t.Fatalf("unexpected config adapter type %T", g.Cfg().GetAdapter())
	}
	adapter.SetContent("database:\n  default:\n    link: \"postgres::@file(test)\"\n")
	if err := Run(context.Background()); err == nil {
		t.Fatal("Run() want error for unsupported driver, got nil")
	}
}
```

- [ ] **Step 6: 修正 `scripts/check-docs.mjs` 的权限码比对（种子框架阶段无权限码时跳过）**

新增 `server/internal/bootstrap/seed/seed.go` 后，check-docs 会因 seed 目录存在非测试 `.go` 而进入权限码比对；阶段 2 的 `seed.All` 为空、尚无权限码，会把 `docs/permissions.md` 的计划清单全部误报为「未在 seed 定义」。将比对收紧为仅当 seed 源码中至少解析出一个权限码时才执行，并更新文件头「检查项」注释（第 4 条的说明改为「两者都存在且 seed 中已出现权限码时才检查」）。在 `if (seedSources.length > 0) { ... }` 块内，把 `seedCodes` 收集后的两个双向比对循环替换为：

```js
// 仅在 seed 已实际定义权限码时才比对（阶段 2 种子框架 All 为空，不触发）
if (seedCodes.size > 0) {
  for (const c of seedCodes) {
    if (!docCodes.has(c)) fail(`权限码未写入 docs/permissions.md: ${c}`);
  }
  for (const c of docCodes) {
    if (!seedCodes.has(c)) fail(`docs/permissions.md 中的权限码未在 seed 定义: ${c}`);
  }
}
```

运行 `cd /root/project/clavis && node scripts/check-docs.mjs`，Expected: `docs-check 通过`。

- [ ] **Step 7: 运行测试并提交**

```bash
cd /root/project/clavis/server
gofmt -w internal/bootstrap
go mod tidy
go test ./internal/bootstrap/... ./manifest/sql
```

Expected: 两个包均通过；`TestRunTwiceIsIdempotent` 验证 10 张表且连续两次执行无错误。若 `g.DB().GetConfig()` 等 API 与计划不同，以实际 GoFrame v2.10.7 编译结果为准（不改变 DDL 语义）。

```bash
cd /root/project/clavis && git add server/go.mod server/go.sum server/internal/bootstrap scripts/check-docs.mjs && git commit -m "feat(server): add seed framework and db:init DDL runner"
```

---
### Task 6: 请求上下文用户与 Auth 认证中间件

**Files:**
- Create: `server/internal/model/context.go`
- Create: `server/internal/middleware/auth.go`
- Test: `server/internal/middleware/auth_test.go`

- [ ] **Step 1: 创建 `server/internal/model/context.go`**

```go
package model

import "context"

// ContextUser 是认证中间件解析 access token 后写入请求上下文的当前用户信息。
type ContextUser struct {
	Uid      int64
	Username string
	Roles    []string
}

type contextUserKey struct{}

// WithUser 把当前用户写入 context。
func WithUser(ctx context.Context, user *ContextUser) context.Context {
	return context.WithValue(ctx, contextUserKey{}, user)
}

// UserFromCtx 从 context 取出当前用户；未认证时返回 nil。
func UserFromCtx(ctx context.Context) *ContextUser {
	user, _ := ctx.Value(contextUserKey{}).(*ContextUser)
	return user
}
```

- [ ] **Step 2: 创建 `server/internal/middleware/auth.go`**

```go
// 文件约定（详见 docs/architecture.md 的鉴权链路与 docs/extension.md）：
//   - 职责：解析 Authorization: Bearer <access token>，校验签名/过期/类型/黑名单后把当前用户写入请求上下文。
//   - 白名单：免登录路由只在下方 publicRoutes 维护（完整路由模板，含 /api/v1 前缀）；新增公开接口改这里并同步文档。
//   - 禁止：不要在本文件写业务逻辑；权限校验属于 permission.go。
package middleware

import (
	"net/http"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/chang110/clavis/internal/consts"
	"github.com/chang110/clavis/internal/model"
	"github.com/chang110/clavis/internal/pkg/jwt"
)

// publicRoute 是免登录路由的匹配键：HTTP 方法 + 完整路由模板（含 /api/v1 前缀）。
type publicRoute struct {
	method string
	path   string
}

// publicRoutes 是免登录路由（按 HTTP 方法 + 完整路由模板匹配，与 /api/v1 分组前缀一致）。
// 新增公开接口时只改这里，并同步 docs/architecture.md 的鉴权链路说明。
var publicRoutes = map[publicRoute]struct{}{
	{method: http.MethodPost, path: "/api/v1/auth/login"}:   {},
	{method: http.MethodPost, path: "/api/v1/auth/refresh"}: {},
}

// currentRoute 返回当前请求命中处理器注册的路由模板（如 /api/v1/system/users/{id}）；
// 未命中路由（如 404）时返回空字符串。
func currentRoute(r *ghttp.Request) string {
	serve := r.GetServeHandler()
	if serve == nil || serve.Handler == nil || serve.Handler.Router == nil {
		return ""
	}
	return serve.Handler.Router.Uri
}

// Auth 返回认证中间件：解析 Authorization: Bearer <access token>，校验后把当前用户写入 ctx。
// 免登录路由见 publicRoutes；未认证统一返回 40100（HTTP 401），由 Response 中间件包装。
func Auth(tokens *jwt.Manager) ghttp.HandlerFunc {
	return func(r *ghttp.Request) {
		if _, ok := publicRoutes[publicRoute{method: r.Method, path: currentRoute(r)}]; ok {
			r.Middleware.Next()
			return
		}
		header := r.Header.Get("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			r.SetError(gerror.NewCode(consts.CodeUnauthorized, "请先登录"))
			return
		}
		tokenStr := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
		if tokenStr == "" {
			r.SetError(gerror.NewCode(consts.CodeUnauthorized, "请先登录"))
			return
		}
		claims, err := tokens.ParseAccessToken(tokenStr)
		if err != nil {
			r.SetError(gerror.NewCode(consts.CodeUnauthorized, "登录已过期或令牌无效"))
			return
		}
		revoked, err := tokens.IsRevoked(r.Context(), claims.ID)
		if err != nil || revoked {
			r.SetError(gerror.NewCode(consts.CodeUnauthorized, "登录已失效，请重新登录"))
			return
		}
		user := &model.ContextUser{
			Uid:      claims.Uid,
			Username: claims.Username,
			Roles:    claims.Roles,
		}
		r.SetCtx(model.WithUser(r.Context(), user))
		r.Middleware.Next()
	}
}
```

- [ ] **Step 3: 创建 `server/internal/middleware/auth_test.go`**

```go
package middleware

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/chang110/clavis/internal/model"
	"github.com/chang110/clavis/internal/pkg/jwt"
)

type authAPI struct{}

type meReq struct {
	g.Meta `path:"/me" method:"get"`
}

type meRes struct {
	Uid      int64    `json:"uid"`
	Username string   `json:"username"`
	Roles    []string `json:"roles"`
}

func (c *authAPI) Me(ctx context.Context, _ *meReq) (*meRes, error) {
	user := model.UserFromCtx(ctx)
	if user == nil {
		return &meRes{}, nil
	}
	return &meRes{Uid: user.Uid, Username: user.Username, Roles: user.Roles}, nil
}

type publicLoginReq struct {
	g.Meta `path:"/auth/login" method:"post"`
}

func (c *authAPI) Login(_ context.Context, _ *publicLoginReq) (*meRes, error) {
	return &meRes{Username: "public"}, nil
}

func TestAuthMiddleware(t *testing.T) {
	tokens, err := jwt.New("test-secret", time.Minute, time.Hour, jwt.NewMemoryBlacklist())
	if err != nil {
		t.Fatal(err)
	}
	base := startServer(t, func(s *ghttp.Server) {
		s.Use(Response(), Auth(tokens))
		s.Group("/api/v1", func(group *ghttp.RouterGroup) {
			group.Bind(&authAPI{})
		})
	})
	access, err := tokens.GenerateAccessToken(7, "alice", []string{"admin"})
	if err != nil {
		t.Fatal(err)
	}
	refresh, err := tokens.GenerateRefreshToken(7, "alice", []string{"admin"})
	if err != nil {
		t.Fatal(err)
	}

	t.Run("missing token", func(t *testing.T) {
		status, body := doRequest(t, http.MethodGet, base+"/api/v1/me", "", nil)
		if status != http.StatusUnauthorized {
			t.Fatalf("status = %d, body = %s", status, body)
		}
		res := decodeResponse(t, body)
		if res.Code != 40100 {
			t.Fatalf("unexpected response: %+v", res)
		}
	})

	t.Run("refresh token rejected as access token", func(t *testing.T) {
		status, body := doRequest(t, http.MethodGet, base+"/api/v1/me", "", map[string]string{"Authorization": "Bearer " + refresh})
		if status != http.StatusUnauthorized {
			t.Fatalf("status = %d, body = %s", status, body)
		}
	})

	t.Run("valid token sets context", func(t *testing.T) {
		status, body := doRequest(t, http.MethodGet, base+"/api/v1/me", "", map[string]string{"Authorization": "Bearer " + access})
		if status != http.StatusOK {
			t.Fatalf("status = %d, body = %s", status, body)
		}
		res := decodeResponse(t, body)
		if res.Code != 0 || string(res.Data) != `{"uid":7,"username":"alice","roles":["admin"]}` {
			t.Fatalf("unexpected response: code=%d data=%s", res.Code, res.Data)
		}
	})

	t.Run("public route without token", func(t *testing.T) {
		status, body := doRequest(t, http.MethodPost, base+"/api/v1/auth/login", "", nil)
		if status != http.StatusOK {
			t.Fatalf("status = %d, body = %s", status, body)
		}
		res := decodeResponse(t, body)
		if res.Code != 0 {
			t.Fatalf("unexpected response: %+v", res)
		}
	})

	t.Run("revoked token rejected", func(t *testing.T) {
		if err := tokens.RevokeToken(context.Background(), access); err != nil {
			t.Fatal(err)
		}
		status, body := doRequest(t, http.MethodGet, base+"/api/v1/me", "", map[string]string{"Authorization": "Bearer " + access})
		if status != http.StatusUnauthorized {
			t.Fatalf("status = %d, body = %s", status, body)
		}
	})
}
```

- [ ] **Step 4: 运行测试并提交**

```bash
cd /root/project/clavis/server
gofmt -w internal/model/context.go internal/middleware
go test ./internal/middleware
```

Expected: `TestResponseMiddleware`、`TestAuthMiddleware` 均通过；未带 token/refresh 冒充/已吊销 token 均返回 HTTP 401 + code 40100。

```bash
cd /root/project/clavis && git add server/internal/model/context.go server/internal/middleware/auth.go server/internal/middleware/auth_test.go && git commit -m "feat(server): add auth middleware and request user context"
```

---

### Task 7: CORS、RequestLog、Permission 中间件与测试

**Files:**
- Create: `server/internal/middleware/cors.go`
- Create: `server/internal/middleware/request_log.go`
- Create: `server/internal/middleware/permission.go`
- Test: `server/internal/middleware/cors_request_log_test.go`
- Test: `server/internal/middleware/permission_test.go`

- [ ] **Step 1: 创建 `server/internal/middleware/cors.go`**

```go
// 文件约定（详见 docs/architecture.md 与 docs/extension.md）：
//   - 职责：跨域响应头与 OPTIONS 预检处理；allowOrigins 来自配置 cors.allowOrigins（逗号分隔）。
//   - 挂载位置：internal/cmd/router.go 的全局中间件链最外层。
//   - 注意：显式列出的来源才回显 Origin、设置 Vary: Origin 并允许 credentials=true（支持 refresh token Cookie）；
//     （*）仅设置 Access-Control-Allow-Origin: *，不发送 credentials；OPTIONS 直接返回 204 不进入后续中间件。
package middleware

import (
	"net/http"
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"
)

// CORS 返回跨域中间件。
func CORS(allowOrigins string) ghttp.HandlerFunc {
	allowed := parseAllowOrigins(allowOrigins)
	allowAll := allowed["*"]
	return func(r *ghttp.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" {
			h := r.Response.Header()
			switch {
			case allowAll:
				h.Set("Access-Control-Allow-Origin", "*")
			case allowed[origin]:
				h.Set("Access-Control-Allow-Origin", origin)
				h.Set("Vary", "Origin")
				h.Set("Access-Control-Allow-Credentials", "true")
			}
			if allowAll || allowed[origin] {
				h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
				h.Set("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization, X-Requested-With, X-Request-Id")
				h.Set("Access-Control-Max-Age", "86400")
			}
		}
		if r.Method == http.MethodOptions {
			r.Response.ClearBuffer()
			r.Response.WriteStatus(http.StatusNoContent)
			return
		}
		r.Middleware.Next()
	}
}

func parseAllowOrigins(value string) map[string]bool {
	result := make(map[string]bool)
	for _, item := range strings.Split(value, ",") {
		if origin := strings.TrimSpace(item); origin != "" {
			result[origin] = true
		}
	}
	return result
}
```

- [ ] **Step 2: 创建 `server/internal/middleware/request_log.go`**

```go
// 文件约定（详见 docs/architecture.md）：
//   - 职责：透传/生成 X-Request-Id，记录 method、path、HTTP 状态码与耗时到 glog。
//   - 挂载位置：router.go 中位于 Response 外层（CORS → RequestLog → Response → Auth → Permission），确保记录最终状态码。
//   - 禁止：不要吞掉或改写 handler 错误/响应。
package middleware

import (
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/util/guid"
)

// HeaderRequestId 是请求 ID 的 HTTP 头名。
const HeaderRequestId = "X-Request-Id"

// RequestLog 返回请求日志中间件。
func RequestLog() ghttp.HandlerFunc {
	return func(r *ghttp.Request) {
		start := time.Now()
		requestId := r.Header.Get(HeaderRequestId)
		if requestId == "" {
			requestId = guid.S()
		}
		r.Response.Header().Set(HeaderRequestId, requestId)
		r.SetCtxVar("requestId", requestId)

		r.Middleware.Next()

		g.Log().Infof(r.Context(), "requestId=%s method=%s path=%s status=%d cost=%s",
			requestId, r.Method, r.URL.Path, r.Response.Status, time.Since(start).Round(time.Millisecond))
	}
}
```

- [ ] **Step 3: 创建 `server/internal/middleware/permission.go`**

```go
// 文件约定（详见 docs/architecture.md 的授权与 docs/extension.md）：
//   - 职责：按 (HTTP method, 路由模板 r.GetCurrentRoute().Route) 匹配 cl_api，再按当前用户角色判定 cl_role_api。
//   - 规则：super_admin 直接放行；未登记 cl_api 的受保护接口默认拒绝（fail-closed，40300），仅 loginOnly 白名单例外；已登记则需角色绑定且 cl_role.status=1；失败返回 40300。
//   - 数据访问：通过 GoFrame ORM 查询 cl_api / cl_role_api / cl_role；角色来自 access token 的 roles claims。
//   - 禁止：不要在路由处理器里重复鉴权；新增模块的 API 由启动同步/接口同步写入 cl_api（阶段 3）。
package middleware

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/chang110/clavis/internal/consts"
	"github.com/chang110/clavis/internal/model"
)

// Permission 返回接口权限中间件。
func Permission() ghttp.HandlerFunc {
	return func(r *ghttp.Request) {
		user := model.UserFromCtx(r.Context())
		route := r.GetCurrentRoute()
		if user == nil || route == nil {
			r.Middleware.Next()
			return
		}
		ok, err := checkPermission(r.Context(), user, r.Method, route.Route)
		if err != nil {
			g.Log().Errorf(r.Context(), "permission check failed: %+v", err)
			r.SetError(gerror.NewCode(consts.CodeInternalError, "权限校验失败"))
			return
		}
		if !ok {
			r.SetError(gerror.NewCode(consts.CodeForbidden))
			return
		}
		r.Middleware.Next()
	}
}

func checkPermission(ctx context.Context, user *model.ContextUser, method, route string) (bool, error) {
	for _, role := range user.Roles {
		if role == consts.RoleSuperAdmin {
			return true, nil
		}
	}
	apiId, err := g.DB().Model("cl_api").Ctx(ctx).Where("method", method).Where("path", route).Value("id")
	if err != nil {
		return false, err
	}
	if apiId.IsNil() || apiId.Int64() == 0 {
		return false, nil // 未登记到 cl_api 的受保护接口默认拒绝，仅 loginOnly 白名单放行
	}
	if len(user.Roles) == 0 {
		return false, nil
	}
	count, err := g.DB().Model("cl_role_api").Ctx(ctx).
		InnerJoin("cl_role", "cl_role.id = cl_role_api.role_id").
		Where("cl_role_api.api_id", apiId.Int64()).
		Where("cl_role.status", 1).
		WhereIn("cl_role.code", user.Roles).
		Count()
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
```

- [ ] **Step 4: 创建 `server/internal/middleware/cors_request_log_test.go`**

```go
package middleware

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

func TestCORSAndRequestLog(t *testing.T) {
	base := startServer(t, func(s *ghttp.Server) {
		s.Use(CORS("https://a.example, https://b.example"), RequestLog())
		s.BindHandler("/ping", func(r *ghttp.Request) {
			r.Response.Write("pong")
		})
	})

	t.Run("allowed origin headers", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodGet, base+"/ping", nil)
		req.Header.Set("Origin", "https://a.example")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != http.StatusOK || string(body) != "pong" {
			t.Fatalf("status=%d body=%q", resp.StatusCode, string(body))
		}
		if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "https://a.example" {
			t.Fatalf("Access-Control-Allow-Origin = %q", got)
		}
		if resp.Header.Get("Access-Control-Allow-Credentials") != "true" || !strings.Contains(resp.Header.Get("Vary"), "Origin") {
			t.Fatalf("unexpected CORS headers: %v", resp.Header)
		}
		if resp.Header.Get(HeaderRequestId) == "" {
			t.Fatal("X-Request-Id is empty")
		}
	})

	t.Run("disallowed origin", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodGet, base+"/ping", nil)
		req.Header.Set("Origin", "https://evil.example")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "" {
			t.Fatalf("Access-Control-Allow-Origin = %q, want empty", got)
		}
	})

	t.Run("request id passthrough", func(t *testing.T) {
		status, _ := doRequest(t, http.MethodGet, base+"/ping", "", map[string]string{HeaderRequestId: "req-123"})
		if status != http.StatusOK {
			t.Fatalf("status = %d", status)
		}
		req, _ := http.NewRequest(http.MethodGet, base+"/ping", nil)
		req.Header.Set(HeaderRequestId, "req-123")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if got := resp.Header.Get(HeaderRequestId); got != "req-123" {
			t.Fatalf("X-Request-Id = %q, want req-123", got)
		}
	})

	t.Run("preflight options", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodOptions, base+"/ping", nil)
		req.Header.Set("Origin", "https://b.example")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusNoContent {
			t.Fatalf("status = %d, want 204", resp.StatusCode)
		}
		if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "https://b.example" {
			t.Fatalf("Access-Control-Allow-Origin = %q", got)
		}
	})
}
```

- [ ] **Step 5: 创建 `server/internal/middleware/permission_test.go`**

```go
package middleware

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"

	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"

	"github.com/chang110/clavis/internal/bootstrap/dbinit"
	"github.com/chang110/clavis/internal/consts"
	"github.com/chang110/clavis/internal/model"
)

func setupPermissionDB(t *testing.T) context.Context {
	t.Helper()
	adapter, ok := g.Cfg().GetAdapter().(*gcfg.AdapterFile)
	if !ok {
		t.Fatalf("unexpected config adapter type %T", g.Cfg().GetAdapter())
	}
	link := fmt.Sprintf("sqlite::@file(%s)", filepath.ToSlash(filepath.Join(t.TempDir(), "permission-test.db")))
	adapter.SetContent(fmt.Sprintf("database:\n  default:\n    link: %q\n", link))
	ctx := context.Background()
	if err := dbinit.Run(ctx); err != nil {
		t.Fatalf("init db: %v", err)
	}
	apiID, err := g.DB().Model("cl_api").Ctx(ctx).Data(g.Map{
		"name": "用户列表", "method": "GET", "path": "/api/v1/system/users", "group": "system",
	}).InsertAndGetId()
	if err != nil {
		t.Fatalf("insert api: %v", err)
	}
	adminID, err := g.DB().Model("cl_role").Ctx(ctx).Data(g.Map{"code": "admin", "name": "管理员", "status": 1}).InsertAndGetId()
	if err != nil {
		t.Fatalf("insert admin role: %v", err)
	}
	if _, err := g.DB().Model("cl_role_api").Ctx(ctx).Data(g.Map{"role_id": adminID, "api_id": apiID}).Insert(); err != nil {
		t.Fatalf("bind admin api: %v", err)
	}
	disabledID, err := g.DB().Model("cl_role").Ctx(ctx).Data(g.Map{"code": "disabled", "name": "禁用角色", "status": 0}).InsertAndGetId()
	if err != nil {
		t.Fatalf("insert disabled role: %v", err)
	}
	if _, err := g.DB().Model("cl_role_api").Ctx(ctx).Data(g.Map{"role_id": disabledID, "api_id": apiID}).Insert(); err != nil {
		t.Fatalf("bind disabled api: %v", err)
	}
	return ctx
}

func TestCheckPermission(t *testing.T) {
	ctx := setupPermissionDB(t)
	cases := []struct {
		name   string
		user   *model.ContextUser
		method string
		route  string
		want   bool
	}{
		{"super_admin bypass", &model.ContextUser{Roles: []string{consts.RoleSuperAdmin}}, "GET", "/api/v1/system/users", true},
		{"unregistered api only requires login", &model.ContextUser{Roles: []string{"admin"}}, "GET", "/api/v1/not-registered", true},
		{"registered api bound role allowed", &model.ContextUser{Roles: []string{"admin"}}, "GET", "/api/v1/system/users", true},
		{"registered api unbound role denied", &model.ContextUser{Roles: []string{"user"}}, "GET", "/api/v1/system/users", false},
		{"registered api no roles denied", &model.ContextUser{}, "GET", "/api/v1/system/users", false},
		{"registered api disabled role denied", &model.ContextUser{Roles: []string{"disabled"}}, "GET", "/api/v1/system/users", false},
		{"other method not registered only requires login", &model.ContextUser{Roles: []string{"admin"}}, "POST", "/api/v1/system/users", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := checkPermission(ctx, c.user, c.method, c.route)
			if err != nil {
				t.Fatalf("checkPermission error = %v", err)
			}
			if got != c.want {
				t.Fatalf("checkPermission = %v, want %v", got, c.want)
			}
		})
	}
}
```

> 说明：`permission_test.go` 依赖 Task 4/5 的 SQLite DDL 与 `dbinit.Run`；若 `checkPermission` 的 `InnerJoin`/`WhereIn` 在 SQLite 上出现表前缀问题，优先改为先查 `cl_api` 再按 `api_id` 查 `cl_role_api` 两次查询（不要把方言 SQL 写进业务代码）。

- [ ] **Step 6: 运行测试并提交**

```bash
cd /root/project/clavis/server
gofmt -w internal/middleware
go test ./internal/middleware ./internal/consts ./internal/pkg/jwt ./internal/bootstrap/...
```

Expected: 全部通过。

```bash
cd /root/project/clavis && git add server/internal/middleware server/go.mod server/go.sum && git commit -m "feat(server): add CORS, request log and permission middleware"
```

---

### Task 8: 命令入口、路由注册、db:init 与 dao 生成

**Files:**
- Create: `server/main.go`
- Create: `server/internal/cmd/cmd.go`
- Create: `server/internal/cmd/server.go`
- Create: `server/internal/cmd/router.go`
- Generate: `server/internal/dao/**`、`server/internal/model/entity/**`、`server/internal/model/do/**`（由 `gf gen dao` 生成，禁止手改）
- Modify: `server/go.mod` / `server/go.sum`（引入 mysql/sqlite 驱动）

- [ ] **Step 1: 创建 `server/main.go`**

```go
// Package main 是 Clavis 后端进程入口。
//
// 约定（详见 docs/development.md）：
//   - 只负责注册数据库驱动并启动 internal/cmd.Main；业务与命令实现放 internal/cmd。
//   - 增加/调整子命令（默认 main、db:init）同步 internal/cmd/cmd.go 与 docs/development.md。
package main

import (
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
	"github.com/gogf/gf/v2/os/gctx"

	"github.com/chang110/clavis/internal/cmd"
)

func main() {
	cmd.Main.Run(gctx.GetInitCtx())
}
```

- [ ] **Step 2: 创建 `server/internal/cmd/cmd.go`**

```go
// Package cmd 提供 Clavis 后端的进程入口、子命令装配与 HTTP 服务启动。
//
// 约定（详见 docs/development.md）：
//   - Main 为默认命令（启动 HTTP 服务）；db:init 为数据库初始化子命令（DDL + 种子，幂等）。
//   - 子命令清单或行为变更时同步 docs/development.md 与 Makefile 的 server-* 目标。
//   - 子命令实现分别放在 server.go / dbinit 包，不要在本文件写业务逻辑。
package cmd

import (
	"context"

	"github.com/gogf/gf/v2/os/gcmd"

	"github.com/chang110/clavis/internal/bootstrap/dbinit"
)

// Main 是 Clavis 后端的根命令。
var Main = &gcmd.Command{
	Name:        "main",
	Usage:       "main [db:init]",
	Brief:       "Clavis HTTP 服务",
	Description: "不传子命令启动 HTTP 服务；db:init 初始化数据库（DDL + 种子，幂等）。",
	Func: func(ctx context.Context, parser *gcmd.Parser) error {
		return runServer(ctx)
	},
}

func init() {
	if err := Main.AddCommand(&gcmd.Command{
		Name:  "db:init",
		Usage: "db:init",
		Brief: "初始化数据库（DDL + 种子，幂等）",
		Func: func(ctx context.Context, parser *gcmd.Parser) error {
			return dbinit.Run(ctx)
		},
	}); err != nil {
		panic(err)
	}
}
```

- [ ] **Step 3: 创建 `server/internal/cmd/server.go`**

```go
// 文件约定（详见 docs/architecture.md 与 docs/development.md）：
//   - 职责：加载配置、构建 JWT Manager、注册路由并阻塞运行 HTTP 服务。
//   - 启动顺序：config.Load → 解析时长 → jwt.NewBlacklist → jwt.New → g.Server() → registerRoutes → s.Run()。
//   - 禁止：不要在本文件注册具体业务路由（唯一登记处是 router.go）。
package cmd

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"

	"github.com/chang110/clavis/internal/config"
	"github.com/chang110/clavis/internal/pkg/jwt"
)

// runServer 加载配置、构建 token 管理器、注册路由并启动 HTTP 服务（阻塞）。
func runServer(ctx context.Context) error {
	cfg, err := config.Load(ctx)
	if err != nil {
		return err
	}
	accessExpire, err := cfg.JWT.AccessExpireDuration()
	if err != nil {
		return err
	}
	refreshExpire, err := cfg.JWT.RefreshExpireDuration()
	if err != nil {
		return err
	}
	blacklist, err := jwt.NewBlacklist(cfg.Redis.Address)
	if err != nil {
		return err
	}
	tokens, err := jwt.New(cfg.JWT.Secret, accessExpire, refreshExpire, blacklist)
	if err != nil {
		return err
	}
	s := g.Server()
	registerRoutes(s, cfg, tokens)
	s.Run()
	return nil
}
```

- [ ] **Step 4: 创建 `server/internal/cmd/router.go`**

```go
// Package cmd 提供进程入口与 HTTP 服务装配。
//
// 约定（详见 docs/extension.md 与 docs/architecture.md）：
//   - 本文件是全站唯一的路由与中间件注册处；新增模块在此 group.Bind(...) 追加一行，已有模块加接口不改这里。
//   - 中间件固定顺序：CORS → RequestLog → Response → Auth → Permission；免登录白名单维护在 internal/middleware/auth.go。
//   - 修改 /api/v1 前缀需同步：cl_api.path 数据、前端 VITE_GLOB_API_URL、refresh Cookie Path（/api/v1/auth）。
//   - 阶段 2 尚无业务模块，group.Bind 留待阶段 3 接入 auth/system/example。
package cmd

import (
	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/chang110/clavis/internal/config"
	"github.com/chang110/clavis/internal/middleware"
	"github.com/chang110/clavis/internal/pkg/jwt"
)

// registerRoutes 把 /api/v1 分组及其中间件注册到 server 上。
func registerRoutes(s *ghttp.Server, cfg *config.Config, tokens *jwt.Manager) {
	s.Group("/api/v1", func(group *ghttp.RouterGroup) {
		group.Middleware(
			middleware.CORS(cfg.CORS.AllowOrigins),
			middleware.RequestLog(),
			middleware.Response(),
			middleware.Auth(tokens),
			middleware.Permission(),
		)
		// 阶段 3：group.Bind(auth.NewV1(), system.NewV1(), example.NewV1())
	})
}
```

- [ ] **Step 5: 引入数据库驱动、运行全部测试与构建**

```bash
cd /root/project/clavis/server
go get github.com/gogf/gf/contrib/drivers/mysql/v2@v2.10.7 github.com/gogf/gf/contrib/drivers/sqlite/v2@v2.10.7
go mod tidy
gofmt -w main.go internal/cmd
go vet ./...
go test ./...
go build ./...
```

Expected: 无输出错误；所有包测试通过；`go.mod` 中 `mysql`/`sqlite` 驱动为直接依赖。

- [ ] **Step 6: 实测 `db:init`（连续两次，验证幂等）**

```bash
cd /root/project/clavis/server
go run main.go db:init
go run main.go db:init
```

Expected: 两次均退出码 0，日志含 `DDL 执行完成：driver=sqlite statements=...`；生成 `server/clavis.db`（已被 .gitignore 忽略）。如 `db:init` 被 gcmd 识别为未知命令，按 `go doc github.com/gogf/gf/v2/os/gcmd.Command.AddCommand` 调整 `cmd.go`，但对外命令名必须保持 `db:init`。

- [ ] **Step 7: 运行 `gf gen dao` 生成 10 张表的 dao/entity/do**

```bash
cd /root/project/clavis/server
export PATH="$(go env GOPATH)/bin:$PATH"
if ! command -v gf >/dev/null 2>&1; then go install github.com/gogf/gf/cmd/gf/v2@v2.10.7; fi
gf gen dao
find internal/dao internal/model/entity internal/model/do -maxdepth 2 -name '*.go' | sort
```

Expected: `internal/dao`、`internal/model/entity`、`internal/model/do` 各出现 10 张表的生成文件（含 `cl_user` 等；部分版本会有 `internal/dao/internal/`，一并提交）；生成文件含 `Code generated` 与 `DO NOT EDIT` 标记。**不要手改这些生成文件**；若需调整，改 DDL 后重跑 `gf gen dao`。

- [ ] **Step 8: 启动服务冒烟验证**

```bash
cd /root/project/clavis/server
mkdir -p tmp
go build -o tmp/clavis .
GF_SERVER_ADDRESS=127.0.0.1:18000 ./tmp/clavis > tmp/server.log 2>&1 &
SERVER_PID=$!
cleanup() { kill "$SERVER_PID" 2>/dev/null || true; wait "$SERVER_PID" 2>/dev/null || true; }
trap cleanup EXIT
for i in $(seq 1 50); do
  if curl -fsS http://127.0.0.1:18000/api.json >/dev/null 2>&1; then break; fi
  sleep 0.2
done
curl -fsS http://127.0.0.1:18000/api.json >/dev/null && echo "server ok"
cleanup
trap - EXIT
```

Expected: 输出 `server ok`；`tmp/server.log` 中无启动错误。此步骤同时验证 `GF_SERVER_ADDRESS` 环境变量覆盖生效。

- [ ] **Step 9: 提交**

```bash
cd /root/project/clavis && git add server/main.go server/internal/cmd server/go.mod server/go.sum server/internal/dao server/internal/model/entity server/internal/model/do && git commit -m "feat(server): wire cmd entry, router, db:init and generated dao"
```

---

### Task 9: CI 增加 server job

**Files:**
- Modify: `.github/workflows/ci.yml`

- [ ] **Step 1: 在 `.github/workflows/ci.yml` 追加 `server` job**

将文件头注释的「后续阶段在此追加 server / web job 与 web/LICENSE 校验」改为「后续阶段在此追加 web job 与 web/LICENSE 校验」，并追加：

```yaml
  server:
    runs-on: ubuntu-latest
    defaults:
      run:
        working-directory: server
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: '1.25.x'
          cache-dependency-path: server/go.sum
      - name: Vet
        run: go vet ./...
      - name: Test
        run: go test ./...
      - name: Build
        run: go build ./...
```

- [ ] **Step 2: 校验 YAML 并提交**

```bash
cd /root/project/clavis
node -e "const fs=require('fs'); const s=fs.readFileSync('.github/workflows/ci.yml','utf8'); if(!s.includes('working-directory: server')||!s.includes('go test ./...')) process.exit(1); console.log('ci ok')"
git add .github/workflows/ci.yml && git commit -m "ci: add server job for vet, test and build"
```

Expected: `ci ok`（本机无 YAML 解析依赖；CI 上由 GitHub 解析）。

---

### Task 10: 文档同步、依赖声明与阶段 2 收尾验证

**Files:**
- Modify: `docs/architecture.md`
- Modify: `docs/configuration.md`
- Modify: `docs/database.md`
- Modify: `docs/development.md`
- Modify: `docs/backend.md`
- Modify: `docs/extension.md`
- Modify: `docs/superpowers/specs/2027-01-01-clavis-design.md`（仅同步被阶段 2 确定的实现细节：中间件顺序、种子签名；不改变范围）
- Modify: `THIRD_PARTY_NOTICES.md`
- Modify: `CHANGELOG.md`
- Modify: `README.md` / `README.en.md`（去掉「server/ 将在后续里程碑落地」的阶段 1 文句）

- [ ] **Step 1: 更新 `docs/architecture.md`**

必须写入的实现事实（与代码一致）：
- 中间件链顺序：`CORS(allowOrigins)` → `RequestLog` → `Response` → `Auth(tokens)` → `Permission`（`CORS/RequestLog/Response` 通过 `s.Use` 全局挂载以覆盖未匹配路由与方法不允许；`Auth/Permission` 只挂 `/api/v1` 分组；工厂形式返回 `ghttp.HandlerFunc`；`RequestLog` 在 `Response` 外层以记录最终状态码）。
- 目录职责补充：`internal/config`（强类型配置加载与校验）、`internal/pkg/jwt`（HS256 双 token 与黑名单）、`internal/bootstrap/dbinit`（DDL 执行 + seed 调用）、`manifest/sql/embed.go`（DDL 嵌入 `sqlfs` 包）。
- 启动流程：`main.go` 注册 mysql/sqlite 驱动 → `cmd.Main` → `config.Load` → `jwt.NewBlacklist`/`jwt.New` → `g.Server()` → `registerRoutes` → `s.Run()`。
- `db:init` 流程：由 `database.default.link` 前缀确定 mysql/sqlite → 执行嵌入的 DDL 全部语句 → `seed.Run` 按 `seed.All` 顺序执行（幂等）。
- JWT：HS256；access payload 含 `uid, username, roles[], typ=access, iss=clavis, sub=uid, jti, iat, exp`；refresh 同理 `typ=refresh`、有效期 7 天；黑名单 jti 默认 gcache、`redis.address` 非空用 Redis；Auth 检查黑名单；未认证统一 40100/HTTP 401。
- 响应：`{code,message,data}`；错误码→HTTP 状态由 `consts.HTTPStatus` 映射（0→200、40000+→400、40100→401、40300→403、40400→404、50000→500、1xxxx→200 业务错误）；`/api/v1/auth/refresh` 直接写纯字符串响应，跳过包装。
- 权限：`cl_api` 按 `(method, route.Route)` 匹配；`super_admin` 放行；未登记受保护接口默认拒绝（fail-closed，40300），仅 loginOnly 白名单例外；已登记按 `cl_role_api JOIN cl_role`（status=1、code in roles）判断；失败 40300/HTTP 403。

- [ ] **Step 2: 更新 `docs/configuration.md`**

- 将 `database.default.link` 默认值改为 SQLite `sqlite::@file(./clavis.db)`，并在说明中给出 MySQL 示例链接；把「默认 MySQL link」的说法改掉。
- 明确 `server/.env.example` 是环境变量模板（复制为 `server/.env`，`server/.env` 已被 `.gitignore` 忽略）；把文中所有 `.env.example` 引用改为 `server/.env.example`。
- 环境变量表至少列出并实测过的项：`GF_SERVER_ADDRESS`、`GF_DATABASE_DEFAULT_LINK`、`GF_DATABASE_DEFAULT_DEBUG`、`GF_JWT_SECRET`、`GF_REDIS_ADDRESS`；其余配置项说明「按 GoFrame `GF_` 规则覆盖」（不要写未经实测的驼峰环境变量名）。
- 补充：`jwt.secret` 必填且至少 32 字节（拒绝空值、公开占位值与过短密钥）；`jwt.accessExpire` / `jwt.refreshExpire` 使用 Go duration 字符串（如 `30m`、`168h`）；`cors.allowOrigins` 逗号分隔，显式来源允许 credentials，`*` 仅允许无 credentials 的跨域请求；`app.syncApiOnStart` 的 API 同步在阶段 3 接入。
- 明确配置由 `internal/config.Load(ctx)` 一次性读取注入，业务代码不直接散落 `g.Cfg().MustGet`。

- [ ] **Step 3: 更新 `docs/database.md`**

- 表清单的字段说明补齐关系表的 `created_at`（`cl_user_role` / `cl_role_menu` / `cl_role_api`），并保持与两份 DDL 一致。
- 新增「DDL 与 db:init 实现（阶段 2）」小节：DDL 路径 `server/manifest/sql/{mysql,sqlite}.sql`；`manifest/sql/embed.go` 的 `sqlfs` 包用 `go:embed` 嵌入；`db:init` 按 `database.default.link` 前缀识别驱动后逐条执行 DDL，再执行 `seed.Run`；MySQL DDL 自动提交不能整体回滚，失败非零退出后可幂等重跑。
- 明确 `cl_api.group` 为 MySQL 保留字（MySQL 用反引号、SQLite 用双引号），两份 DDL 的表/字段/唯一约束/索引保持语义一致。
- 更新种子说明：`internal/bootstrap/seed/seed.go` 的 `All` 为有序清单 `[]seed.Module{{Name, Seed}}`；模块文件导出 `Seed<Module>(ctx)`（如同一包内 `SeedSystem`）；所有 seed 按唯一键判重、幂等、禁依赖固定自增 ID；阶段 2 `All` 为空，阶段 3 起登记业务种子。
- 说明开发期生成流程：`cd server && go run main.go db:init && gf gen dao`（`hack/config.yaml` 指向本地 SQLite）；生成文件不手改。

- [ ] **Step 4: 更新 `docs/development.md`**

- 启动一节补充：默认 SQLite 数据文件 `server/clavis.db`（已被 `.gitignore` 忽略）；可 `cp server/.env.example server/.env` 后用 `GF_` 变量覆盖；`go run main.go db:init` 可重复执行。
- CI 表追加 `server` 行：`go vet ./...` + `go test ./...` + `go build ./...`（working-directory `server`，Go 1.25）；把「后续阶段将追加 server ...」改为「已包含 server job；后续阶段追加 web job 与 web/LICENSE 校验」。
- 常用命令确认包含：`go run main.go db:init`、`go run main.go`、`gf gen dao`、`go vet ./... && go test ./...`、`node scripts/check-docs.mjs`（全部与实现一致）。

- [ ] **Step 5: 更新 `docs/backend.md` 与 `docs/extension.md`**

- `docs/backend.md` 目录约定表补充 `internal/config`、`internal/pkg/jwt`、`internal/bootstrap/dbinit`、`manifest/sql/embed.go`；说明配置一次性加载、中间件工厂签名与顺序、`hack/config.yaml` 指向本地 SQLite、生成 dao 前先 `go run main.go db:init`。
- `docs/extension.md` 的 `router.go` 示例更新为工厂形式与顺序：

```go
s.Group("/api/v1", func(group *ghttp.RouterGroup) {
	group.Middleware(
		middleware.CORS(cfg.CORS.AllowOrigins),
		middleware.RequestLog(),
		middleware.Response(),
		middleware.Auth(tokens),
		middleware.Permission(),
	)
	group.Bind(
		auth.NewV1(),
		system.NewV1(),
		example.NewV1(),
	)
})
```

- 把 `docs/extension.md` 中种子文件的 `Seed(ctx)` 约定改为导出 `Seed<Module>(ctx)` 并登记到 `seed.All` 的 `[]seed.Module`（与 `docs/database.md` 一致）；保留权限码与 `docs/permissions.md` 的 CI 校验说明。
- 同步设计文档中受阶段 2 实现影响的表述（不改变范围）：§4.1/§11.3 的中间件顺序示意改为 `CORS → RequestLog → Response → Auth → Permission`（说明 RequestLog 位于 Response 外层以记录最终 HTTP 状态）；§4.8/§11.3 的模块种子签名改为导出 `Seed<Module>(ctx)` 并在 `seed.All` 的 `[]seed.Module` 登记。

- [ ] **Step 6: 更新 `THIRD_PARTY_NOTICES.md` 与 `CHANGELOG.md`**

`THIRD_PARTY_NOTICES.md` 的「Go 直接依赖」占位替换为表格（版本以 `server/go.mod` 实际值为准）：

```markdown
| 组件 | 版本 | 许可证 | 版权声明 / 来源 |
|---|---|---|---|
| [GoFrame](https://github.com/gogf/gf) (`github.com/gogf/gf/v2`) | v2.10.7 | MIT | Copyright (c) 2017 GoFrame Team https://goframe.org |
| GoFrame MySQL 驱动 (`github.com/gogf/gf/contrib/drivers/mysql/v2`) | v2.10.7 | MIT | 同 GoFrame |
| GoFrame SQLite 驱动 (`github.com/gogf/gf/contrib/drivers/sqlite/v2`) | v2.10.7 | MIT | 同 GoFrame |
| [golang-jwt/jwt](https://github.com/golang-jwt/jwt) (`github.com/golang-jwt/jwt/v5`) | 以 go.mod 为准（v5.x） | MIT | 版权与许可证原文见上游 LICENSE |
```

`CHANGELOG.md` 的 `## [Unreleased]` → `### Added` 追加：
- 后端底座：GoFrame 工程与强类型配置、统一响应 `{code,message,data}` 与错误码/HTTP 状态映射、JWT 双 token 与 jti 黑名单（gcache/Redis 可选）、CORS/RequestLog/Response/Auth/Permission 中间件
- `db:init` 数据库初始化（MySQL/SQLite 幂等 DDL + Go 种子框架）、10 张表与 `gf gen dao` 生成的数据层
- CI 增加 `server` job（`go vet` / `go test` / `go build`）

- [ ] **Step 7: 更新 README 中的阶段说明**

把 `README.md` 第 39 行的 `> 后端 `server/`、前端 `web/` 将在后续里程碑落地；当前仓库处于骨架阶段。` 改为 `> 后端 `server/` 已提供 GoFrame 后端底座（`cd server && go run main.go db:init` 可初始化 SQLite）；前端 `web/` 将在后续阶段落地。`；把 `README.en.md` 第 18 行的 `> `server/` and `web/` land in later milestones; this repository is at the skeleton stage.` 改为 `> The backend `server/` provides the GoFrame foundation (`cd server && go run main.go db:init` initializes SQLite); the frontend `web/` lands in a later stage.`；其他快速开始命令保持不变。

- [ ] **Step 8: 验证 docs-check（权限码脚本已在 Task 5 修正）**

```bash
cd /root/project/clavis && node scripts/check-docs.mjs
```

Expected: `docs-check 通过`（若报新文件缺少「约定」文件头，按提示补齐对应文件头后再运行）。

- [ ] **Step 9: 全量收尾验证（阶段 2 Gate）**

```bash
cd /root/project/clavis
node scripts/check-docs.mjs
make license-check
cd server
gofmt -l main.go internal/config internal/consts internal/middleware internal/model internal/pkg internal/bootstrap internal/cmd
go vet ./...
go test ./...
go build ./...
cd ..
git status --short
```

Expected: `docs-check 通过`；`gofmt -l` 无输出；`go vet`/`go test`/`go build` 全部通过；`git status --short` 仅显示本 Task 修改的文件（提交后为空）。再执行一次 `cd server && go run main.go db:init` 应成功（幂等）。

- [ ] **Step 10: 提交文档与收尾修改**

```bash
cd /root/project/clavis && git add docs/architecture.md docs/configuration.md docs/database.md docs/development.md docs/backend.md docs/extension.md docs/superpowers/specs/2027-01-01-clavis-design.md THIRD_PARTY_NOTICES.md CHANGELOG.md README.md README.en.md && git commit -m "docs: sync server foundation docs, notices and changelog"
```

---

## 阶段 2 完成核对

- [ ] `cd server && go run main.go db:init` 连续执行两次成功，SQLite 生成 10 张 `cl_*` 表
- [ ] `cd server && go run main.go` 可启动（`/api.json` 可访问），`GF_SERVER_ADDRESS` 覆盖生效
- [ ] `cd server && go vet ./... && go test ./... && go build ./...` 全部通过
- [ ] `gf gen dao` 产物（10 张表）已提交且未手改
- [ ] `node scripts/check-docs.mjs` 与 `make license-check` 通过
- [ ] 文档已同步：`docs/architecture.md`、`configuration.md`、`database.md`、`development.md`、`backend.md`、`extension.md`、`README*.md`、`THIRD_PARTY_NOTICES.md`、`CHANGELOG.md`
- [ ] 阶段 2 未引入业务模块 API/controller/logic/service/真实业务种子（留给阶段 3）

## Self-Review 记录

- **Spec 覆盖**：设计 §4.1 启动与配置、§4.2 响应/错误码/HTTP 状态、§4.3 JWT 双 token 与黑名单、§4.4 授权中间件、§4.7 十张表 DDL、§4.8 种子框架、§7 阶段 2 文档与 Gate 全部覆盖；阶段 3 的业务接口与真实种子明确不在本计划内。
- **决策偏差说明**：中间件顺序较设计示意调整了 `RequestLog` 与 `Response` 的位置（日志需记录包装后的最终状态码），已同步 `docs/architecture.md` 与 `docs/extension.md`；种子文件签名按同包多文件的实际约束统一为 `Seed<Module>(ctx)` 并在文档中说明；DAL 查询全部通过 GoFrame ORM，未写 MySQL 方言 SQL（测试中的 `sqlite_master` 查询仅用于测试断言）。
- **已知待阶段 3 接入**：真实 auth/system/example 控制器与 `group.Bind`、`app.syncApiOnStart` 的 API 同步、`seed_<module>.go` 业务种子、bcrypt 密码哈希（届时 `go get golang.org/x/crypto` 并更新 `THIRD_PARTY_NOTICES.md`）。
- **类型/名称一致性**：模块路径 `github.com/chang110/clavis` 贯穿所有 Go import；错误码名称 `CodeInvalidParam/CodeUnauthorized/CodeForbidden/CodeNotFound/CodeInternalError` 在所有引用处一致；`jwt.TokenTypeAccess/TokenTypeRefresh` 与测试一致；`seed.Module`/`seed.All`/`seed.Run` 与文档一致；`consts.RoleSuperAdmin` 与权限测试一致。
- **验证风险提示**：GoFrame 具体版本（v2.10.7）中 `gcache`/`gredis` 方法签名、`ghttp.Server.Use/SetAddr`、`gcmd` 对 `db:init` 的解析、`gf gen dao` 生成文件命名（含 `internal/dao/internal`）等细节若与示例代码有出入，以 `go doc`/编译结果为准只做局部适配，不改变对外命令、响应格式与约定。