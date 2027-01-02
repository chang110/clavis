# 本地开发

## 环境要求

| 工具 | 版本 | 说明 |
|---|---|---|
| Go | ≥ 1.25 | GoFrame v2.10.x 要求；`GOTOOLCHAIN=auto` 会自动拉取 |
| Node | ^22.18 或 ^24.12 | Vben 5.7 要求 |
| pnpm | 11.16.0 | `corepack enable` 自动使用 `packageManager` 指定版本 |
| gf CLI | v2.10.x | `go install github.com/gogf/gf/cmd/gf/v2@v2.10.7`（`~/go/bin` 加入 PATH） |
| MySQL | 8.x（可选） | 不装则用 SQLite |

## 启动

```bash
# 后端（默认 SQLite）
cd server
go run main.go db:init   # 建表 + 种子（幂等，可重复执行）
export GF_JWT_SECRET=$(openssl rand -hex 32)   # 或写入 server/.env
go run main.go           # :8000，OpenAPI 在 /api.json 与 /swagger；启动时自动同步接口

# 前端（另一个终端；web/ 后续阶段落地）
cd web
pnpm install
pnpm dev:ele             # :5777，代理 /api -> http://127.0.0.1:8000
```

- 默认 SQLite 数据文件为 `server/clavis.db`（已被 `.gitignore` 忽略）
- 可在 `server/` 下执行 `cp .env.example .env`，通过 `GF_` 环境变量覆盖配置（`server/.env` 已被忽略，禁止提交真实密钥）；启动前必须在 `.env` 或进程环境变量设置至少 32 字节随机 `jwt.secret`（如 `GF_JWT_SECRET=$(openssl rand -hex 32)`），空值、占位值或过短会拒绝启动；例如 `GF_SERVER_ADDRESS=127.0.0.1:18000 go run main.go`
- `go run main.go db:init` 可重复执行（DDL 与种子均幂等）

默认账号：`admin / 123456`（种子写入，首次登录后请修改）。`db:init` 按 `seed.All` 顺序执行幂等种子：`system` 写入内置角色（`super_admin`/`admin`/`user`）、37 个菜单节点（含 27 个按钮权限码）、2 个字典类型及 5 条字典数据、管理员账号与角色菜单绑定；`example` 写入 3 篇示例文章（按标题含软删除判重）。种子可重复执行，不会覆盖已有业务数据。

## 冒烟脚本

后端完成 `db:init` 并启动后执行：

```bash
bash server/hack/smoke.sh
# 指定地址或账号：
BASE_URL=http://127.0.0.1:8000 ADMIN_USER=admin ADMIN_PASS=123456 bash server/hack/smoke.sh
```

脚本依赖 `bash`、`curl`，以及 `node`（优先）或 `python3`（回退）解析 JSON，不依赖 `jq`；依次验证登录、`/api/v1/auth/codes`、示例文章列表、创建并删除测试文章，任一步失败打印响应并以非零退出。

## 测试与检查

```bash
# 后端
cd server && go vet ./... && go test ./...

# 前端
cd web && pnpm check:type && pnpm build:ele

# 文档与约定（根目录）
node scripts/check-docs.mjs
```

## 常用命令

| 目的 | 命令 |
|---|---|
| 启动后端 | `cd server && go run main.go` |
| 初始化数据库 | `cd server && go run main.go db:init` |
| 生成数据层 | `cd server && gf gen dao` |
| 生成 service | `cd server && gf gen service` |
| 生成 controller 骨架 | `cd server && gf gen ctrl` |
| 启动前端 | `cd web && pnpm install && pnpm dev:ele` |
| 类型检查 | `cd web && pnpm check:type` |
| 构建前端 | `cd web && pnpm build:ele` |
| 文档检查 | `node scripts/check-docs.mjs` |
| 后端测试 | `cd server && go vet ./... && go test ./...` |
| 冒烟测试 | `bash server/hack/smoke.sh` |

根目录还提供便捷 Makefile 目标：`make docs-check`、`make license-check` 等（见根 `Makefile`）。

## CI

GitHub Actions（`.github/workflows/ci.yml`）在 push 到 `main` 与所有 Pull Request 上运行：

| job | 命令 | 说明 |
|---|---|---|
| `license-check` | `make license-check` | 校验 `LICENSE`、`THIRD_PARTY_NOTICES.md` 关键内容 |
| `docs-check` | `node scripts/check-docs.mjs` | 校验必需文档、链接、文件头约定、权限码一致性 |
| `server` | `go vet ./...` + `go test ./...` + `go build ./...` | working-directory `server`，Go 1.25 |

已包含 `server` job；后续阶段追加 `web` job 与 `web/LICENSE` 校验。修改检查规则时同步更新本文件与 PR 模板。

## 常见问题

- **Go 版本不够**：确认 `go env GOTOOLCHAIN` 为 `auto`（必要时 `go env -w GOTOOLCHAIN=auto`），或安装 Go 1.25+
- **pnpm 版本不对**：执行 `corepack enable`，或 `npm i -g pnpm@11.16.0`
- **端口占用**：改 `server/manifest/config/config.yaml` 的 `server.address`，或用 `GF_SERVER_ADDRESS` 覆盖
