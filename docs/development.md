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
go run main.go db:init   # 建表 + 种子（幂等）
go run main.go           # :8000，OpenAPI 在 /api.json 与 /swagger

# 前端
cd web
pnpm install
pnpm dev:ele             # :5777，代理 /api -> http://127.0.0.1:8000
```

默认账号：`admin / 123456`。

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
| 冒烟测试 | `bash server/hack/smoke.sh` |

根目录还提供便捷 Makefile 目标：`make docs-check`、`make license-check` 等（见根 `Makefile`）。

## CI

GitHub Actions（`.github/workflows/ci.yml`）在 push 到 `main` 与所有 Pull Request 上运行：

| job | 命令 | 说明 |
|---|---|---|
| `license-check` | `make license-check` | 校验 `LICENSE`、`THIRD_PARTY_NOTICES.md` 关键内容 |
| `docs-check` | `node scripts/check-docs.mjs` | 校验必需文档、链接、文件头约定、权限码一致性 |

后续阶段将追加 `server`（`go vet` + `go test` + `go build`）与 `web`（`pnpm check:type` + `pnpm build:ele`）job；修改检查规则时同步更新本文件与 PR 模板。

## 常见问题

- **Go 版本不够**：确认 `go env GOTOOLCHAIN` 为 `auto`（必要时 `go env -w GOTOOLCHAIN=auto`），或安装 Go 1.25+
- **pnpm 版本不对**：执行 `corepack enable`，或 `npm i -g pnpm@11.16.0`
- **端口占用**：改 `server/manifest/config/config.yaml` 的 `server.address`
