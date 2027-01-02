# 本地开发

## 环境要求

| 工具 | 版本 | 说明 |
|---|---|---|
| Go | ≥ 1.25 | GoFrame v2.10.x 要求；`GOTOOLCHAIN=auto` 会自动拉取 |
| Node | ^22.18.0 或 ^24.0.0 | Vben 5.7.0 `engines.node` 要求 |
| pnpm | 10.33.4 | `web/package.json` 的 `packageManager` 字段；`corepack enable` 或 `npx -y pnpm@10.33.4` |
| gf CLI | v2.10.x | `go install github.com/gogf/gf/cmd/gf/v2@v2.10.7`（`~/go/bin` 加入 PATH） |
| MySQL | 8.x（可选） | 不装则用 SQLite |
| Docker Engine + Docker Compose v2 | 最新稳定 | 可选；部署模板构建与部署走查需要，确认 `docker compose version` |

## 启动

```bash
# 后端（默认 SQLite）
cd server
go run main.go db:init   # 建表 + 种子（幂等，可重复执行）
export GF_JWT_SECRET=$(openssl rand -hex 32)   # 或写入 server/.env
go run main.go           # :8000，OpenAPI 在 /api.json 与 /swagger；启动时自动同步接口

# 前端（另一个终端）
cd web
npx -y pnpm@10.33.4 install --frozen-lockfile
npx -y pnpm@10.33.4 dev:ele   # :5777，代理 /api -> http://127.0.0.1:8000
```

- 默认 SQLite 数据文件为 `server/clavis.db`（已被 `.gitignore` 忽略）
- 可在 `server/` 下执行 `cp .env.example .env`，通过 `GF_` 环境变量覆盖配置（`server/.env` 已被忽略，禁止提交真实密钥）；启动前必须在 `.env` 或进程环境变量设置至少 32 字节随机 `jwt.secret`（如 `GF_JWT_SECRET=$(openssl rand -hex 32)`），空值、占位值或过短会拒绝启动；例如 `GF_SERVER_ADDRESS=127.0.0.1:18000 go run main.go`
- `go run main.go db:init` 可重复执行（DDL 与种子均幂等）
- 前端开发端口 `:5777`，Vite 将 `/api` 代理到 `http://127.0.0.1:8000`（见 `web/apps/web-ele/vite.config.ts`；改后端端口需同步修改代理目标）
- 安装前端依赖时若不想触发本地 git hooks，可设 `CI=true`（CI 环境已自动设置）
- 本机若已通过 `corepack enable` 启用项目声明的 pnpm 10.33.4，可直接用 `pnpm` 替换 `npx -y pnpm@10.33.4`
- 生产/集成部署走查使用 `deploy/` 的 Docker Compose 栈（MySQL 8 + 可选 Redis + server + Nginx web），步骤见 [部署指南](./deployment.md)；首次需在仓库根执行 `cp deploy/.env.example deploy/.env` 并填写必填密码与 `GF_JWT_SECRET`

默认账号：`admin / 123456`（种子写入，首次登录后请修改）。`db:init` 按 `seed.All` 顺序执行幂等种子：`system` 写入内置角色（`super_admin`/`admin`/`user`）、37 个菜单节点（含 27 个按钮权限码）、2 个字典类型及 5 条字典数据、管理员账号与角色菜单绑定；`example` 写入 3 篇示例文章（按标题含软删除判重）。种子可重复执行，不会覆盖已有业务数据。

## 冒烟脚本

后端完成 `db:init` 并启动后执行：

```bash
bash server/hack/smoke.sh
# 指定地址或账号：
BASE_URL=http://127.0.0.1:8000 ADMIN_USER=admin ADMIN_PASS=123456 bash server/hack/smoke.sh
```

脚本依赖 `bash`、`curl`，以及 `node`（优先）或 `python3`（回退）解析 JSON，不依赖 `jq`；依次验证登录、`/api/v1/auth/codes`、示例文章列表、创建并删除测试文章，任一步失败打印响应并以非零退出。

后端 `go test ./...` 包含基于真实 HTTP 与临时 SQLite 的集成/验收测试，其中 `server/internal/cmd/acceptance_test.go` 的 `TestAcceptanceReadonlyRole` 覆盖设计文档 §6.4 第 5 步只读角色场景，无需预先启动后端或占用 8000 端口。

前端不引入前端单测；页面验证通过 `pnpm check:type`、`pnpm build:ele` 与真实浏览器（Playwright）端到端冒烟完成，覆盖登录、首页统计、用户/角色/菜单/接口/字典/文章页面操作与控制台错误检查。

## 测试与检查

```bash
# 后端
cd server && gofmt -l . && go vet ./... && go test ./... && go build ./...

# 前端
cd web && npx -y pnpm@10.33.4 check:type && npx -y pnpm@10.33.4 build:ele

# 文档与许可证（根目录）
node scripts/check-docs.mjs
make license-check
make deploy-check
```

## 常用命令

| 目的 | 命令 |
|---|---|
| 启动后端 | `cd server && go run main.go` |
| 初始化数据库 | `cd server && go run main.go db:init` |
| 生成数据层 | `cd server && gf gen dao` |
| 生成 service | `cd server && gf gen service` |
| 生成 controller 骨架 | `cd server && gf gen ctrl` |
| 启动前端 | `cd web && npx -y pnpm@10.33.4 install --frozen-lockfile && npx -y pnpm@10.33.4 dev:ele` |
| 类型检查 | `cd web && npx -y pnpm@10.33.4 check:type` |
| 构建前端 | `cd web && npx -y pnpm@10.33.4 build:ele` |
| 文档检查 | `node scripts/check-docs.mjs` |
| 部署模板检查 | `make deploy-check` |
| 许可证检查 | `make license-check` |
| 后端测试 | `cd server && go vet ./... && go test ./...` |
| 冒烟测试 | `bash server/hack/smoke.sh` |

根目录还提供便捷 Makefile 目标：`make docs-check`、`make deploy-check`、`make license-check` 等（见根 `Makefile`）。

## CI

GitHub Actions（`.github/workflows/ci.yml`）在 push 到 `main` 与所有 Pull Request 上运行：

| job | 命令 | 说明 |
|---|---|---|
| `license-check` | `make license-check` | 校验根 `LICENSE`、`web/LICENSE`（MIT）、`web/README.md` 上游基线说明与 `THIRD_PARTY_NOTICES.md` 关键内容 |
| `docs-check` | `node scripts/check-docs.mjs` 后 `make deploy-check` | 校验必需文档、链接、文件头约定、权限码一致性，并运行部署模板静态校验（`scripts/check-deploy.mjs`，有 Docker 时含 compose 配置解析） |
| `server` | `go vet ./...` + `go test ./...` + `go build ./...` | working-directory `server`，Go 1.25 |
| `web` | `pnpm install --frozen-lockfile` + `pnpm check:type` + `pnpm build:ele` | working-directory `web`，Node 24 + pnpm 10.33.4（含 `web/pnpm-lock.yaml` 缓存） |

修改检查规则时同步更新本文件与 PR 模板。

## 常见问题

- **Go 版本不够**：确认 `go env GOTOOLCHAIN` 为 `auto`（必要时 `go env -w GOTOOLCHAIN=auto`），或安装 Go 1.25+
- **pnpm 版本不对**：执行 `corepack enable` 使用 `web/package.json` 声明的 10.33.4，或统一用 `npx -y pnpm@10.33.4 <command>`，或 `npm i -g pnpm@10.33.4`
- **端口占用**：后端默认监听 `:8000`；本地 8000 被占用时用 `GF_SERVER_ADDRESS=127.0.0.1:18000 go run main.go` 覆盖（不要改 `config.yaml` 默认值），但前端开发代理 `web/apps/web-ele/vite.config.ts` 硬编码指向 `http://127.0.0.1:8000`，需同步调整代理目标或释放 8000；前端端口用 `VITE_PORT` 或 `--port` 参数。生产部署默认经 `web` 的 Nginx 在 `HTTP_PORT=8080` 暴露，见 [部署指南](./deployment.md)
- **前端 401 / 刷新失败**：确认后端已启动并设置 `jwt.secret`，浏览器已允许 `clavis_refresh_token` Cookie（跨域时来源必须在 `cors.allowOrigins` 中显式列出）
- **首次打开页面 Vite 报 504 Outdated Optimize Dep**：等待依赖预构建完成后刷新；持续出现可删除 `web/node_modules/.vite` 后重启开发服务器
