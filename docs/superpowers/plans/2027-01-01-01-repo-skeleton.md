# Clavis 仓库骨架实现计划（阶段 1）

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 建立 Clavis 的开源仓库骨架：许可证与版权声明、AI 协作入口、根文档与 docs 骨架、文档/约定校验脚本、PR/Issue 模板、根 Makefile 与 CI（license-check + docs-check）。

**Architecture:** 本阶段只产出文档、脚本与配置，不含前后端业务代码。文档是后续阶段（server/web 实现）的规范来源；`scripts/check-docs.mjs` 是后续 CI 与本地都执行的「文档/约定」守门脚本，它对尚未存在的文件（`server/**`、`web/**`、权限码 seed）自动跳过，等对应阶段出现后再生效。

**Tech Stack:** Node ≥ 20（仅用内置模块）、GitHub Actions、Makefile、Markdown。

**关联设计：** `docs/superpowers/specs/2027-01-01-clavis-design.md`（下称「设计文档」）§1.1、§3、§7 阶段 1、§9、§10、§11、§12。

---

## 文件结构（本计划产出）

| 文件 | 职责 |
|---|---|
| `.gitignore` / `.editorconfig` | 仓库基础忽略与格式约定 |
| `LICENSE` | Clavis 自身 MIT 许可证（`Copyright (c) 2027 Clavis Authors`） |
| `THIRD_PARTY_NOTICES.md` | 第三方组件许可证与版权声明 |
| `AGENTS.md` / `CLAUDE.md` / `.github/copilot-instructions.md` | AI 协作入口（AGENTS.md 为唯一权威） |
| `README.md` / `README.en.md` | 中文主文档 / 英文简版 |
| `CONTRIBUTING.md` / `CHANGELOG.md` | 贡献指南 / 变更记录（Keep a Changelog） |
| `docs/architecture.md` 等 10 份 | 开发文档骨架（后续阶段随实现补全校对） |
| `scripts/check-docs.mjs` | 文档链接、必需文件、文件头约定、权限码一致性校验 |
| `.github/PULL_REQUEST_TEMPLATE.md`、`.github/ISSUE_TEMPLATE/*.yml` | PR / Issue 模板 |
| `Makefile` | 根级便捷命令 |
| `.github/workflows/ci.yml` | CI：`license-check` + `docs-check` |

---

### Task 1: 仓库基础文件（忽略规则、编辑器规范、LICENSE）

**Files:**
- Create: `.gitignore`
- Create: `.editorconfig`
- Create: `LICENSE`

- [ ] **Step 1: 创建 `.gitignore`**

```gitignore
# OS / IDE
.DS_Store
.idea/
.vscode/*
!.vscode/extensions.json
*.swp

# Env
.env
.env.local
.env.*.local

# Go
server/bin/
server/tmp/
server/clavis.db
server/clavis.db-*
*.exe
*.test
*.out

# Node / pnpm / Vben
node_modules/
.turbo/
.vite/
dist/
*.tsbuildinfo
.eslintcache

# Logs / coverage
logs/
coverage/
```

- [ ] **Step 2: 创建 `.editorconfig`**

```ini
root = true

[*]
charset = utf-8
end_of_line = lf
insert_final_newline = true
trim_trailing_whitespace = true
indent_style = space
indent_size = 2

[*.go]
indent_style = tab
indent_size = 4

[Makefile]
indent_style = tab

[*.{md,sql}]
trim_trailing_whitespace = false
```

- [ ] **Step 3: 创建 `LICENSE`（MIT 全文，版权行为 `Copyright (c) 2027 Clavis Authors`）**

```text
MIT License

Copyright (c) 2027 Clavis Authors

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```

- [ ] **Step 4: 验证并提交**

Run:
```bash
cd /root/project/clavis && test -s LICENSE && test -s .gitignore && test -s .editorconfig && grep -q "MIT License" LICENSE
```
Expected: 退出码 0，无输出。

```bash
cd /root/project/clavis && git add .gitignore .editorconfig LICENSE && git commit -m "chore: add repo baseline files (.gitignore, editorconfig, LICENSE)"
```

---

### Task 2: 第三方许可证与版权声明

**Files:**
- Create: `THIRD_PARTY_NOTICES.md`

- [ ] **Step 1: 创建 `THIRD_PARTY_NOTICES.md`**

内容要点（对应设计文档 §9.1）：
- 表格列出：GoFrame v2（MIT，`Copyright (c) 2017 GoFrame Team https://goframe.org`，通过 `go.mod` 依赖引入，不复制源码）、Vue Vben Admin v5.7.0（MIT，`Copyright (c) 2024-present, Vben`，代码裁剪复制至 `web/`，许可证原文保留在 `web/LICENSE`）。注：Vben v5.7.0 tag 未内置字体资源（其 `packages/@core/base/design/src/fonts/` 仅存在于上游 main 分支），故不含字体条目
- 列出后续将引入的直接依赖占位分组（「Go 直接依赖」「npm 直接依赖」两节，写明：引入时更新本文件；当前阶段为空）
- 末尾写明维护规则：依赖增删时更新本文件（同提交）

```markdown
# Third-Party Notices

Clavis 使用或派生自以下第三方开源项目。各组件的版权与许可证声明如下，完整许可证文本见对应上游仓库或仓库内标注路径。

## 框架与派生代码

| 组件 | 许可证 | 版权声明 | 使用方式 |
|---|---|---|---|
| [GoFrame](https://github.com/gogf/gf) v2 | MIT | Copyright (c) 2017 GoFrame Team https://goframe.org | `server/go.mod` 依赖引入，不复制源码 |
| [Vue Vben Admin](https://github.com/vbenjs/vue-vben-admin) v5.7.0 | MIT | Copyright (c) 2024-present, Vben | 代码裁剪并修改后位于 `web/`，上游许可证原文保留在 `web/LICENSE` |

> 注：基线 Vben v5.7.0 tag 不包含字体资源（其 `packages/@core/base/design/src/fonts/` 仅存在于上游 main 分支）；若未来升级引入字体等 OFL 资源，请在此补充声明与许可文本位置。

## Go 直接依赖

> 引入/移除依赖时，请在同一个提交中更新本表。

（当前阶段尚未引入，见 `server/go.mod`）

## npm 直接依赖

> 引入/移除依赖时，请在同一个提交中更新本表；可用 `pnpm licenses list` 辅助生成。

（当前阶段尚未引入，见 `web/apps/web-ele/package.json`）

## 维护规则

1. 依赖增删、Vben 升级时，同一提交更新本文件
2. `web/LICENSE` 与上游 Vben 许可证必须原样保留，不得覆盖或删除
3. 详细规则见 `docs/superpowers/specs/2027-01-01-clavis-design.md` §9
```

- [ ] **Step 2: 验证并提交**

Run:
```bash
cd /root/project/clavis && test -s THIRD_PARTY_NOTICES.md && grep -q "GoFrame" THIRD_PARTY_NOTICES.md && grep -q "Vben" THIRD_PARTY_NOTICES.md && grep -q "GoFrame Team" THIRD_PARTY_NOTICES.md
```
Expected: 退出码 0。

```bash
cd /root/project/clavis && git add THIRD_PARTY_NOTICES.md && git commit -m "docs: add third-party license notices"
```

---

### Task 3: AI 协作入口三件套

**Files:**
- Create: `AGENTS.md`
- Create: `CLAUDE.md`
- Create: `.github/copilot-instructions.md`

- [ ] **Step 1: 创建 `AGENTS.md`（唯一权威，按设计文档 §12.2 模板）**

```markdown
# Clavis — AI 协作说明

本文件是 Clavis 项目对 AI 编码助手的唯一权威说明。开始任务前先读完本文件，再按「动手前必读」进入对应文档。

## 项目速览

- 技术栈：后端 GoFrame v2（Go ≥ 1.25，`server/`）；前端 Vue Vben Admin 5.7 + Element Plus（`web/`，pnpm 11）
- 端口：后端 `:8000`，前端开发 `:5777`；接口前缀 `/api/v1`
- 响应体：`{code, message, data}`，`code=0` 成功；HTTP 401 未认证（触发前端刷新），HTTP 403 无权限
- 数据表统一前缀 `cl_`；权限码 `模块:资源:动作`；刷新令牌 Cookie 名 `clavis_refresh_token`
- 设计文档：`docs/superpowers/specs/2027-01-01-clavis-design.md`
- 目录地图：`server/` GoFrame 后端 · `web/` Vben 5 前端 monorepo · `docs/` 开发文档 · `scripts/` 校验脚本 · `deploy/` 部署模板 · `.github/` CI 与模板

## 动手前必读（按任务）

| 任务 | 先读 |
|---|---|
| 新增 API / 模块 / 页面 / 权限码 / 配置 / 错误码 | `docs/extension.md`（照清单做） |
| 改表结构 | `docs/database.md` + `server/manifest/sql/{mysql,sqlite}.sql` 两份 + `gf gen dao` |
| 改配置 | `docs/configuration.md` |
| 改前端页面 / 菜单 | `docs/frontend.md` |
| 提 PR / 提交规范 | `CONTRIBUTING.md` |

## 硬性约定（不得违反）

1. **原创**：仓库任何文件不得出现其他开源 admin 框架的名称、标识、命名或文案；命名只用本项目体系（`cl_` 前缀、`模块:资源:动作`、`clavis_refresh_token`）
2. **文档同提交**：代码变更必须在同一提交更新对应文档，并更新 `CHANGELOG.md` 的 `Unreleased` 段
3. **Vben 上游文件**：最小改动，保留 `web/LICENSE` 与版权注释；`packages/`、`internal/` 非必要不改
4. **扩展登记**：路由与中间件只在 `server/internal/cmd/router.go` 注册；菜单与权限码只写在 `server/internal/bootstrap/seed/seed_<module>.go`（或通过后台菜单管理）
5. **生成文件不手改**：`internal/dao`、`internal/model/entity`、`internal/model/do`、`internal/service` 与 `gf gen ctrl` 骨架用 `gf gen ...` 重新生成
6. **权限码**：格式 `scope:resource:action`，新增后同步 `docs/permissions.md`（CI 会校验一致性）
7. **SQL**：一律走 GoFrame ORM，不写 MySQL 方言；DDL 两份（mysql/sqlite）同步改且幂等；种子用 Go 写（`internal/bootstrap/seed`）且幂等
8. **文件头注释**：新增/修改关键文件时写文件头「约定」块（职责 / 该改哪里 / 禁止事项 / 相关文档，见设计 §12.3）

## 常用命令

| 目的 | 命令 |
|---|---|
| 初始化数据库（SQLite 默认） | `cd server && go run main.go db:init` |
| 启动后端 | `cd server && go run main.go` |
| 后端测试 | `cd server && go vet ./... && go test ./...` |
| 生成数据层代码 | `cd server && gf gen dao` |
| 生成 service 接口 | `cd server && gf gen service` |
| 生成 controller 骨架 | `cd server && gf gen ctrl` |
| 启动前端 | `cd web && pnpm install && pnpm dev:ele` |
| 前端类型检查 | `cd web && pnpm check:type` |
| 构建前端 | `cd web && pnpm build:ele` |
| 文档与约定检查 | `node scripts/check-docs.mjs` |

## 提交前检查清单

- [ ] `cd server && go vet ./... && go test ./...`
- [ ] `cd web && pnpm check:type && pnpm build:ele`
- [ ] `make license-check`
- [ ] `node scripts/check-docs.mjs`
- [ ] 对应文档已更新（列出路径）
- [ ] `CHANGELOG.md` 的 `Unreleased` 段已更新
- [ ] 无第三方项目痕迹
```

- [ ] **Step 2: 创建 `CLAUDE.md`（精简引用，指向 AGENTS.md）**

```markdown
# CLAUDE.md

本项目的 AI 协作约定见 [AGENTS.md](./AGENTS.md)（唯一权威）。
扩展流程见 [docs/extension.md](./docs/extension.md)，设计与规范见 [docs/superpowers/specs/2027-01-01-clavis-design.md](./docs/superpowers/specs/2027-01-01-clavis-design.md)。

要点速记：文档随代码同提交；路由只在 `server/internal/cmd/router.go` 登记；菜单/权限码只走 `server/internal/bootstrap/seed/seed_<module>.go` 或后台菜单管理；生成文件不手改；命名遵守 `cl_` / `模块:资源:动作`；仓库内不出现其他 admin 框架痕迹。
```

- [ ] **Step 3: 创建 `.github/copilot-instructions.md`**

```markdown
# Copilot instructions — Clavis

完整约定见 `AGENTS.md`（唯一权威）与 `docs/extension.md`（扩展流程）。

必须遵守：
- 文档与代码同提交，更新 `CHANGELOG.md` 的 `Unreleased` 段
- 路由与中间件只在 `server/internal/cmd/router.go` 注册；菜单/权限码只写在 `server/internal/bootstrap/seed/seed_<module>.go`（或通过后台菜单管理）
- 生成文件（`internal/dao`、`internal/model/entity`、`internal/model/do`、`internal/service`、`gf gen ctrl` 骨架）不手改
- 权限码格式 `scope:resource:action`，新增后同步 `docs/permissions.md`
- 命名只用 `cl_` 前缀 / `模块:资源:动作` / `clavis_refresh_token`；不引入其他开源 admin 框架的名称、文案或代码
- 新增/修改关键文件时写文件头「约定」注释块
```

- [ ] **Step 4: 验证并提交**

Run:
```bash
cd /root/project/clavis && test -s AGENTS.md && test -s CLAUDE.md && test -s .github/copilot-instructions.md && grep -q "docs/extension.md" AGENTS.md
```
Expected: 退出码 0。

```bash
cd /root/project/clavis && git add AGENTS.md CLAUDE.md .github/copilot-instructions.md && git commit -m "docs: add AI collaboration guides (AGENTS.md, CLAUDE.md, copilot instructions)"
```

---

### Task 4: 根文档（README 中英文、CONTRIBUTING、CHANGELOG）

**Files:**
- Create: `README.md`
- Create: `README.en.md`
- Create: `CONTRIBUTING.md`
- Create: `CHANGELOG.md`

- [ ] **Step 1: 创建 `README.md`（阶段 1 版本，后续阶段随实现完善「快速开始」）**

````markdown
# Clavis

Clavis 是一个开源的中后台管理框架：后端基于 [GoFrame v2](https://github.com/gogf/gf)，前端基于 [Vue Vben Admin 5](https://github.com/vbenjs/vue-vben-admin)（Element Plus）。

> 当前处于 `0.1.0` 开发阶段（见 [CHANGELOG.md](./CHANGELOG.md) 与 [docs/roadmap.md](./docs/roadmap.md)）。

## 特性

- 认证：JWT access token + HttpOnly Cookie refresh token，支持刷新轮换与登出拉黑（Redis 可选）
- 授权：自实现 RBAC（用户 → 角色 → 菜单/按钮权限码、API 权限）
- 菜单与路由：后端菜单树驱动前端动态路由，Vben `accessMode: 'backend'`
- 系统模块：用户、角色、菜单、API、字典；另含示例模块
- 数据库：MySQL 8 为主，SQLite 可选（本地开箱与测试）
- 工程规范：扩展流程、文档同步、许可证合规、AI 协作约定（`AGENTS.md`）

## 技术栈

| 层 | 技术 |
|---|---|
| 后端 | Go（≥ 1.25）、GoFrame v2、MySQL 8 / SQLite |
| 前端 | Vue 3、Vite、TypeScript、Element Plus、Vue Vben Admin 5.7、pnpm 11 |

## 目录结构

```
clavis/
├── server/         # GoFrame 后端
├── web/            # Vue Vben Admin 5.7（裁剪版，Element Plus）
├── deploy/         # docker-compose、Dockerfile、Nginx 示例
├── docs/           # 开发文档（见下方文档索引）
├── scripts/        # 文档与约定检查脚本
├── AGENTS.md       # AI 协作约定（唯一权威）
├── CONTRIBUTING.md # 贡献指南
└── CHANGELOG.md    # 变更记录
```

## 快速开始

> 后端 `server/`、前端 `web/` 将在后续里程碑落地；当前仓库处于骨架阶段。

```bash
# 后端初始化数据库（默认 SQLite）并启动
cd server && go run main.go db:init && go run main.go

# 前端开发（另一个终端）
cd web && pnpm install && pnpm dev:ele
```

后端地址 http://127.0.0.1:8000（接口前缀 `/api/v1`），前端 http://localhost:5777。

默认管理员：`admin / 123456`（首次登录后请修改）。

## 文档

| 文档 | 说明 |
|---|---|
| [架构说明](./docs/architecture.md) | 总体架构、中间件链、鉴权链路 |
| [扩展指南](./docs/extension.md) | 新增 API / 模块 / 页面 / 权限码 / 配置 / 错误码 |
| [后端开发](./docs/backend.md) | 分层约定、代码生成命令 |
| [前端开发](./docs/frontend.md) | Vben 裁剪说明、新增页面与菜单 |
| [配置说明](./docs/configuration.md) | 配置项与环境变量 |
| [数据库](./docs/database.md) | 表结构与关系 |
| [权限模型](./docs/permissions.md) | RBAC 模型与权限码清单 |
| [本地开发](./docs/development.md) | 环境、启动、测试、常用命令 |
| [部署指南](./docs/deployment.md) | Docker、Nginx、生产注意 |
| [路线图](./docs/roadmap.md) | 里程碑与后续计划 |
| [设计文档](./docs/superpowers/specs/2027-01-01-clavis-design.md) | 完整设计规范 |

## 贡献

欢迎提交 Issue 与 Pull Request，请先阅读 [CONTRIBUTING.md](./CONTRIBUTING.md) 与 [AGENTS.md](./AGENTS.md)（AI 编码助手必读）。

## 致谢

感谢以下开源项目：

- [GoFrame](https://github.com/gogf/gf)（MIT）
- [Vue Vben Admin](https://github.com/vbenjs/vue-vben-admin)（MIT）
- [Element Plus](https://github.com/element-plus/element-plus)（MIT）

第三方许可证与版权声明见 [THIRD_PARTY_NOTICES.md](./THIRD_PARTY_NOTICES.md)。

## 许可证

[MIT](./LICENSE) © 2027 Clavis Authors
````

- [ ] **Step 2: 创建 `README.en.md`（英文简版，与中文版结构一致）**

````markdown
# Clavis

Clavis is an open-source admin framework: **GoFrame v2** backend + **Vue Vben Admin 5** (Element Plus) frontend.

> Status: `0.1.0` in development. See [CHANGELOG.md](./CHANGELOG.md) and [docs/roadmap.md](./docs/roadmap.md).

## Features

- Auth: JWT access token + HttpOnly refresh Cookie (rotation, logout blacklist, optional Redis)
- Authz: built-in RBAC (user → role → menu/button permissions & API permissions)
- Routing: backend-driven menu tree, Vben `accessMode: 'backend'`
- Modules: user, role, menu, API, dictionary, plus an example module
- Databases: MySQL 8 primary, SQLite optional
- Engineering conventions: extension guide, docs-in-sync, license compliance, AI collaboration guide (`AGENTS.md`)

## Quick Start

> `server/` and `web/` land in later milestones; this repository is at the skeleton stage.

```bash
# backend (default SQLite)
cd server && go run main.go db:init && go run main.go

# frontend
cd web && pnpm install && pnpm dev:ele
```

Backend at http://127.0.0.1:8000 (API prefix `/api/v1`), frontend at http://localhost:5777.

Default account: `admin / 123456` (change it after first login).

## Documentation

Chinese documentation lives in `docs/` (start with [README.md](./README.md) and [AGENTS.md](./AGENTS.md) for contributors/AI agents). Key docs: [architecture](./docs/architecture.md), [extension guide](./docs/extension.md), [configuration](./docs/configuration.md), [design spec](./docs/superpowers/specs/2027-01-01-clavis-design.md).

## Contributing

See [CONTRIBUTING.md](./CONTRIBUTING.md) and [AGENTS.md](./AGENTS.md).

## Acknowledgements

- [GoFrame](https://github.com/gogf/gf) (MIT)
- [Vue Vben Admin](https://github.com/vbenjs/vue-vben-admin) (MIT)
- [Element Plus](https://github.com/element-plus/element-plus) (MIT)

See [THIRD_PARTY_NOTICES.md](./THIRD_PARTY_NOTICES.md) for third-party licenses.

## License

[MIT](./LICENSE) © 2027 Clavis Authors
````

- [ ] **Step 3: 创建 `CONTRIBUTING.md`**

````markdown
# 贡献指南

感谢你参与 Clavis。提交前请阅读本指南与 [AGENTS.md](./AGENTS.md)。

## 开发环境

- Go ≥ 1.25（`GOTOOLCHAIN=auto` 可自动拉取工具链）
- Node ^22.18 或 ^24.12，pnpm 11.16（`corepack enable`）
- MySQL 8（可选，默认用 SQLite）

## 开始开发

1. 读 [AGENTS.md](./AGENTS.md) 与 [docs/extension.md](./docs/extension.md)
2. Fork 并新建分支：`feat/<scope>/<summary>`、`fix/<scope>/<summary>`、`docs/<summary>`
3. 按 `docs/extension.md` 的流程改代码；同步更新文档与 `CHANGELOG.md` 的 `Unreleased` 段
4. 本地检查：

```bash
(cd server && go vet ./... && go test ./...)
(cd web && pnpm check:type && pnpm build:ele)
make license-check
node scripts/check-docs.mjs
```

## 提交规范（Conventional Commits）

格式：`<type>(<scope>): <说明>`

- type：`feat`、`fix`、`docs`、`refactor`、`test`、`chore`、`ci`
- scope：`server`、`web`、`docs`、`ci`、`deploy`（可省略）
- 示例：`feat(server): add batch disable users api`、`docs: update extension guide`

## PR 要求

- 填写 [PR 模板](./.github/PULL_REQUEST_TEMPLATE.md) 的检查清单
- 功能/接口/配置/表结构变更必须同 PR 更新文档
- 不包含其他开源 admin 框架的名称、文案或复制代码
- 新增/修改关键文件时写文件头「约定」注释（见设计文档 §12.3）

## 代码风格

- Go：`gofmt`、`go vet`；接口定义放 `server/api/<module>/v1`，业务放 `internal/logic`
- 前端：遵循仓库 lint 配置；页面放 `web/apps/web-ele/src/views/<module>/<page>/index.vue`
- 注释与文档以中文为主

## 许可证

提交贡献即表示你同意以 [MIT](./LICENSE) 许可证发布你的贡献。
````

- [ ] **Step 4: 创建 `CHANGELOG.md`**

```markdown
# Changelog

本项目遵循 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.1.0/) 与 [语义化版本](https://semver.org/lang/zh-CN/)。

## [Unreleased]

### Added

- 仓库骨架：`.gitignore`、`.editorconfig`、`LICENSE`
- 第三方许可证与版权声明 `THIRD_PARTY_NOTICES.md`
- AI 协作入口：`AGENTS.md`、`CLAUDE.md`、`.github/copilot-instructions.md`
- 根文档：`README.md`、`README.en.md`、`CONTRIBUTING.md`
- 开发文档骨架：`docs/*.md`（architecture、extension、backend、frontend、configuration、database、permissions、development、deployment、roadmap）
- 文档与约定校验脚本 `scripts/check-docs.mjs`
- PR / Issue 模板、根 `Makefile`
- CI：`license-check`、`docs-check`
```

- [ ] **Step 5: 验证并提交**

Run:
```bash
cd /root/project/clavis && for f in README.md README.en.md CONTRIBUTING.md CHANGELOG.md; do test -s "$f" || exit 1; done && echo OK
```
Expected: `OK`

```bash
cd /root/project/clavis && git add README.md README.en.md CONTRIBUTING.md CHANGELOG.md && git commit -m "docs: add README, CONTRIBUTING and CHANGELOG"
```

---

### Task 5: docs 骨架（10 份文档）

**Files:**
- Create: `docs/architecture.md`
- Create: `docs/extension.md`
- Create: `docs/backend.md`
- Create: `docs/frontend.md`
- Create: `docs/configuration.md`
- Create: `docs/database.md`
- Create: `docs/permissions.md`
- Create: `docs/development.md`
- Create: `docs/deployment.md`
- Create: `docs/roadmap.md`

> 所有文档必须以真实内容起步（后续阶段随实现校对补全），不得写「待补充」「TBD」。

- [ ] **Step 1: 创建 `docs/architecture.md`**

内容（从设计文档 §4.1–§4.4、§5 提炼）：

````markdown
# 架构说明

## 总览

```mermaid
flowchart LR
  B[浏览器 / web-ele] -->|"HTTP /api/v1"| S[GoFrame server]
  S --> MW1[CORS] --> MW2[Response] --> MW3[RequestLog] --> MW4[Auth] --> MW5[Permission]
  MW5 --> C[Controller] --> L[Logic] --> D[DAO] --> DB[(MySQL / SQLite)]
```

## 后端分层

| 层 | 目录 | 职责 |
|---|---|---|
| 接口定义 | `server/api/<module>/v1` | 入出参结构 + `g.Meta`（path/method/校验 `v:`） |
| 控制器 | `server/internal/controller/<module>` | 只做转发，不写业务 |
| 业务逻辑 | `server/internal/logic/<module>` | 业务实现；`gf gen service` 生成接口到 `internal/service` |
| 数据访问 | `server/internal/dao`、`internal/model/entity`、`internal/model/do` | `gf gen dao` 生成，不手改 |
| 中间件 | `server/internal/middleware` | CORS / Response / RequestLog / Auth / Permission |
| 种子 | `server/internal/bootstrap/seed` | 模块化 Go 种子，`db:init` 执行，幂等 |

## 中间件链（顺序）

1. `middleware.CORS`：跨域（配置项 `cors.allowOrigins`）
2. `middleware.Response`：统一响应 `{code, message, data}` 与错误码 → HTTP 状态映射
3. `middleware.RequestLog`：method/path/status/耗时/请求 ID 写入 glog
4. `middleware.Auth`：解析 `Authorization: Bearer`，设置当前用户到 ctx；白名单 `/auth/login`、`/auth/refresh`
5. `middleware.Permission`：按 `(method, 路由模板)` 查 `cl_api` 与角色绑定，未授权返回 40300

## 鉴权链路

1. `POST /api/v1/auth/login` → 返回 `{accessToken}` 并下发 HttpOnly Cookie `clavis_refresh_token`
2. 后续请求携带 `Authorization: Bearer <accessToken>`
3. access token 过期/无效 → HTTP 401 → 前端自动 `POST /api/v1/auth/refresh` 换取新 token 并重放请求；失败则登出
4. 权限判定：角色 → `cl_role_api` → `cl_api`；`super_admin` 角色直接放行
5. 按钮级权限码：`/auth/codes` 返回当前用户所有菜单节点的 `permission`

## 错误码

| 错误码 | HTTP | 含义 |
|---|---|---|
| `0` | 200 | 成功 |
| `40000`+ | 400 | 参数校验失败/请求非法 |
| `40100` | 401 | 未认证（token 缺失/过期/无效） |
| `40300` | 403 | 已认证但无权限 |
| `40400` | 404 | 资源不存在 |
| `50000` | 500 | 服务内部错误 |
| `1xxxx` | 200 | 业务错误（如用户名已存在） |

## 相关文档

[扩展指南](./extension.md) · [后端开发](./backend.md) · [前端开发](./frontend.md) · [配置](./configuration.md) · [权限](./permissions.md)
````

- [ ] **Step 2: 创建 `docs/extension.md`**

内容（从设计文档 §11 提炼为面向读者的操作指南，保留全部步骤与清单）：

````markdown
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
| 新增配置项 | `server/manifest/config/config.yaml` + 读取处 | `.env.example` | `docs/configuration.md` |
| 新增错误码 | `server/internal/consts/code.go` | — | `docs/architecture.md` |
| 新增中间件 | `server/internal/middleware/` | `internal/cmd/router.go` 挂到分组 | `docs/architecture.md` |
| 只加菜单（不改代码） | 后台「系统管理 → 菜单管理」 | — | — |

## 新增一个 API（已有模块）

示例：用户模块加「批量禁用」`POST /api/v1/system/users/batch-disable`。

1. `server/api/system/v1/user.go` 增加 Req/Res（`g.Meta` 的 path **不写** `/api/v1` 前缀，入参用 `v:` 校验）
2. `cd server && gf gen ctrl`，在 `internal/controller/system/` 实现方法，转发到 `service.User()` 对应方法
3. 在 `internal/logic/system/user/` 实现业务，`gf gen service` 更新 `internal/service`
4. 权限码：优先复用已有（如 `system:user:update`）；确需新增则在 `internal/bootstrap/seed/seed_system.go` 增加按钮节点与 `permission`
5. API 记录：无需手工处理（启动时 `app.syncApiOnStart` 自动补齐，或 `POST /api/v1/system/apis/sync`）
6. 后台「角色管理」给角色授权（分配 API / 菜单）
7. 补测试（正常 + 权限/校验异常路径）
8. 更新 `docs/permissions.md`（新增权限码时）、`docs/architecture.md`（新增错误码时）、`CHANGELOG.md`

## 新增后端模块（以 example 为范本）

1. 两份 DDL 同步加表（`CREATE TABLE IF NOT EXISTS`，字段 `snake_case`，含 `created_at` / `updated_at`，软删除加 `deleted_at`）
2. `cd server && gf gen dao` 生成 `dao` / `entity` / `do`
3. `server/api/<module>/v1/<entity>.go` 定义接口
4. `gf gen ctrl` 生成骨架并在 `internal/controller/<module>/` 实现，模块导出 `NewV1()`
5. `internal/logic/<module>/<entity>.go` 实现业务，`gf gen service`
6. `internal/cmd/router.go` 的 `group.Bind(...)` 加一行（**唯一手工登记点**）
7. 新建 `internal/bootstrap/seed/seed_<module>.go` 导出 `Seed(ctx) error`，写菜单/按钮权限/字典；在 `internal/bootstrap/seed/seed.go` 的 `All` 有序清单登记
8. 补测试（logic 单测 + 集成用例）
9. 前端页面：`views/<module>/<entity>/index.vue` + `api/<module>/<entity>.ts`；菜单 `component` = `/<module>/<entity>/index`
10. 更新 `docs/database.md`、`docs/permissions.md`、`README.md` 功能清单、`CHANGELOG.md`

### router.go 结构（全站唯一路由/中间件注册处）

```go
s.Group("/api/v1", func(group *ghttp.RouterGroup) {
    group.Middleware(middleware.CORS, middleware.Response, middleware.RequestLog, middleware.Auth, middleware.Permission)
    group.Bind(
        auth.NewV1(),
        system.NewV1(),
        example.NewV1(),
        // 新增模块：在此加一行
    )
})
```

## 新增前端页面

1. 页面：`web/apps/web-ele/src/views/<module>/<page>/index.vue`
2. API：`web/apps/web-ele/src/api/<module>/<page>.ts`（类型用 `namespace`）
3. 菜单：后台菜单管理新增（类型 `menu`，`component` = `/<module>/<page>/index`，`name` 唯一），或在模块 seed 声明
4. 按钮权限：`v-access:code="'<module>:<page>:create'"`（权限码须先在菜单/按钮节点定义）
5. 无需改前端路由：`router/access.ts` 通过 `import.meta.glob('../views/**/*.vue')` 自动收录，路由由 `/menu/all` 下发

## 扩展自检清单

- [ ] 四件套齐全：`api`、`controller`、`logic`、`service`（数据表另有 `dao`/`entity`/`do`）
- [ ] 新模块已在 `internal/cmd/router.go` 登记；新 API 无需改 router
- [ ] 菜单/按钮权限已在 `seed_<module>.go` 定义；新 seed 文件已在 `seed.go` 的 `All` 登记
- [ ] `cl_api` 可由启动同步 / `POST /api/v1/system/apis/sync` 自动补齐（不手工维护 API 种子）
- [ ] 两份 DDL 同步修改且幂等
- [ ] `docs/permissions.md` 与 seed 中的权限码一致（CI `docs-check`）
- [ ] 新增逻辑有测试
- [ ] 关键文件已写/更新文件头「约定」注释
- [ ] `CHANGELOG.md` 的 `Unreleased` 段已更新

## 单一事实来源

| 信息 | 唯一来源 | 派生/自动同步 |
|---|---|---|
| 路由与中间件 | `internal/cmd/router.go` | API 记录自动同步到 `cl_api` |
| 菜单与权限码初始值 | `internal/bootstrap/seed/seed_<module>.go` | `db:init` 写入；`/auth/codes` 实时计算 |
| 表结构 | `manifest/sql/{mysql,sqlite}.sql` | `gf gen dao` 生成 `dao/entity/do` |
| 权限码文档 | `docs/permissions.md` | CI 校验与 seed 一致 |
| 配置项 | `manifest/config/config.yaml` | `docs/configuration.md`、`.env.example` |
| 接口文档 | 代码 `g.Meta` 注解 | 自动生成 `/api.json`、`/swagger` |
````

- [ ] **Step 3: 创建 `docs/backend.md`**

````markdown
# 后端开发指南

技术栈：Go ≥ 1.25 + GoFrame v2（`github.com/gogf/gf/v2` v2.10.x）。

## 目录约定

| 目录 | 说明 | 是否手写 |
|---|---|---|
| `api/<module>/v1/` | 入出参结构 + `g.Meta` 路由注解 + `v:` 校验 | 手写 |
| `internal/controller/<module>/` | 控制器，只转发 service | `gf gen ctrl` 生成骨架 + 手写方法 |
| `internal/logic/<module>/` | 业务实现 | 手写 |
| `internal/service/` | 服务接口 | `gf gen service` 生成，不手改 |
| `internal/dao/`、`internal/model/entity/`、`internal/model/do/` | 数据层 | `gf gen dao` 生成，不手改 |
| `internal/middleware/` | 中间件 | 手写 |
| `internal/bootstrap/seed/` | 模块化种子数据（Go，幂等） | 手写 |
| `internal/consts/` | 常量、错误码 | 手写 |
| `internal/cmd/` | 命令入口与 `router.go` 路由注册 | 手写 |
| `manifest/sql/{mysql,sqlite}.sql` | 建表 DDL（仅 DDL，两份同步） | 手写 |
| `manifest/config/config.yaml` | 配置 | 手写 |

## 代码生成

```bash
cd server
gf gen dao       # 表 -> internal/dao、internal/model/entity、internal/model/do
gf gen service   # internal/logic -> internal/service 接口
gf gen ctrl      # api -> internal/controller 骨架
```

- `hack/config.yaml` 中配置了 `gf` CLI 使用的数据库连接（仅开发期使用，不写真实密钥）
- 生成文件保留 `Code generated ... DO NOT EDIT` 标记，**禁止手改**

## 约定

- 错误返回使用 `internal/consts/code.go` 中定义的错误码（`gcode.New`），由 `middleware.Response` 统一包装
- 入参校验用 GoFrame `v:` 标签，校验失败由中间件转为 `40000` + 中文 message
- 业务错误（用户名已存在、不能删除内置角色等）使用 `1xxxx` 段错误码，HTTP 200
- 数据库访问一律走 `dao`/`g.DB()`/`g.Model()`，**不写 MySQL 方言 SQL**
- 所有列表接口统一分页参数 `page`（默认 1）、`pageSize`（默认 20，最大 100），响应 `{list, total, page, pageSize}`
- 新增模块/接口的完整步骤见 [扩展指南](./extension.md)
````

- [ ] **Step 4: 创建 `docs/frontend.md`**

````markdown
# 前端开发指南

技术栈：Vue Vben Admin 5.7.0（裁剪为单应用 `apps/web-ele`）+ Element Plus + Vue 3 + Vite + pnpm 11。

## 目录（关键部分）

```
web/
├── apps/web-ele/
│   ├── src/
│   │   ├── api/            # 接口层：core/（认证）、system/、example/
│   │   ├── router/         # access.ts（后端菜单驱动动态路由）
│   │   ├── views/          # 页面：<module>/<page>/index.vue
│   │   ├── preferences.ts  # 项目偏好覆盖
│   │   └── ...
│   ├── .env.development    # VITE_GLOB_API_URL=/api/v1
│   └── .env.production
├── packages/               # Vben 内核包（非必要不改）
├── internal/               # Vben 构建配置（非必要不改）
├── pnpm-workspace.yaml
└── LICENSE                 # 上游 Vben MIT 许可证（必须保留）
```

## 关键约定

- `preferences.ts` 覆盖：`app.accessMode: 'backend'`、`app.enableRefreshToken: true`、`app.name: 'Clavis'`、`app.defaultHomePath: '/dashboard/index'`
- 接口前缀：`VITE_GLOB_API_URL=/api/v1`；全部接口经 `/api/v1` 下发
- 响应约定：`{code, message, data}`，`code === 0` 成功（Vben `defaultResponseInterceptor` 默认配置）
- HTTP 401 触发自动刷新（`POST /auth/refresh` 返回纯字符串 token）；403 无权限
- 认证接口与后端对应：

| 前端函数 | 方法/路径 | 后端返回 |
|---|---|---|
| `loginApi` | `POST /auth/login` | `{ code, message, data: { accessToken } }` |
| `refreshTokenApi` | `POST /auth/refresh` | 纯字符串新 access token（不包装） |
| `logoutApi` | `POST /auth/logout` | `{ code, message, data: null }` |
| `getAccessCodesApi` | `GET /auth/codes` | `{ code, message, data: string[] }` |
| `getUserInfoApi` | `GET /user/info` | `{ code, message, data: UserInfo }` |
| `getAllMenusApi` | `GET /menu/all` | `{ code, message, data: RouteRecordStringComponent[] }` |

- 菜单 `component` 路径规则：`/<module>/<page>/index` → 对应 `src/views/<module>/<page>/index.vue`（Vben 归一化后映射）
- 按钮权限：`v-access:code="'system:user:create'"`
- 新增页面步骤见 [扩展指南](./extension.md#新增前端页面)

## 开发命令

```bash
cd web
pnpm install
pnpm dev:ele       # 开发（:5777）
pnpm check:type    # 类型检查
pnpm build:ele     # 构建 web-ele
```
````

- [ ] **Step 5: 创建 `docs/configuration.md`**

```markdown
# 配置说明

配置文件：`server/manifest/config/config.yaml`。支持 GoFrame 环境变量覆盖（`GF_` 前缀，如 `GF_DATABASE_DEFAULT_LINK`）。

| 配置项 | 默认值 | 说明 |
|---|---|---|
| `server.address` | `:8000` | HTTP 监听地址 |
| `server.openapiPath` | `/api.json` | OpenAPI JSON 路径 |
| `server.swaggerPath` | `/swagger` | Swagger UI 路径 |
| `logger.level` | `all` | 日志级别 |
| `logger.stdout` | `true` | 是否输出到标准输出 |
| `database.default.link` | MySQL link | 数据库连接串；SQLite 示例 `sqlite::@file(./clavis.db)` |
| `database.default.debug` | `true` | 是否打印 SQL 调试日志（生产建议 `false`） |
| `jwt.secret` | 空（必填） | JWT 签名密钥（至少 32 字节随机值；禁止占位值） |
| `jwt.accessExpire` | `30m` | access token 有效期 |
| `jwt.refreshExpire` | `168h` | refresh token 有效期（7 天） |
| `jwt.cookieName` | `clavis_refresh_token` | refresh token 的 Cookie 名 |
| `jwt.cookieSecure` | `false` | 生产 HTTPS 环境应设为 `true` |
| `redis.address` | 空 | 配置后黑名单改用 Redis，否则用本地 gcache |
| `cors.allowOrigins` | `*` | 允许的跨域来源 |
| `app.syncApiOnStart` | `true` | 启动时自动同步路由到 `cl_api`（幂等，只增不删） |

## 环境变量

| 环境变量 | 对应配置 | 示例 |
|---|---|---|
| `GF_SERVER_ADDRESS` | `server.address` | `:8000` |
| `GF_DATABASE_DEFAULT_LINK` | `database.default.link` | `sqlite::@file(./clavis.db)` |
| `GF_JWT_SECRET` | `jwt.secret` | 随机长串 |
| `GF_REDIS_ADDRESS` | `redis.address` | `127.0.0.1:6379` |

完整环境变量见 `.env.example`（后端部署）。

## 前端环境变量

| 变量 | 文件 | 值 | 说明 |
|---|---|---|---|
| `VITE_GLOB_API_URL` | `web/apps/web-ele/.env.development` / `.env.production` | `/api/v1` | 接口前缀，须与后端一致 |
| `VITE_NITRO_MOCK` | `web/apps/web-ele/.env.development` | `false` | 关闭 Vben mock |
| `VITE_PORT` | `web/apps/web-ele/.env.development` | `5777` | 开发端口 |

修改任何配置项后，请同步更新本文件与 `.env.example`。
```

- [ ] **Step 6: 创建 `docs/database.md`**

````markdown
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
````

- [ ] **Step 7: 创建 `docs/permissions.md`**

```markdown
# 权限模型与权限码

## RBAC 模型

- 用户 ──(多对多)── 角色 ──(多对多)── 菜单（含按钮）与 API
- 内置超级管理员角色 `super_admin`：绕过权限判定，不可删除、不可改 `code`，内置管理员账号不可移除该角色
- 接口权限：按 `(HTTP method, 路由模板)` 匹配 `cl_api`，取用户所有角色绑定的 API 集合，命中放行；未登记或未绑定任何 API 的受保护路径默认拒绝（`40300`，fail-closed），仅 loginOnly 白名单与 `super_admin` 例外；未命中返回 `40300`（HTTP 403）
- 按钮权限：`GET /auth/codes` 返回当前用户所有菜单节点的 `permission`（去重），前端用 `v-access:code` 控制按钮显示

## 权限码规范

- 格式：`模块:资源:动作`（如 `system:user:create`）
- 动作词表：`list`、`create`、`update`、`delete`，自定义动作需在本文件登记
- 权限码只定义在菜单/按钮节点（`cl_menu.permission`），种子写在 `server/internal/bootstrap/seed/seed_<module>.go`
- **本文件必须列出完整权限码（不要用 `a\|b` 简写）**，CI 会校验本文件与 seed 中权限码一致

## 权限码清单

> 阶段 3 落地后填写；当前为计划清单（与设计文档 §4.4 一致）。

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
| `super_admin` | 超级管理员 | 内置，绕过全部权限校验 |
| `admin` | 管理员 | 默认拥有系统管理权限（按种子绑定） |
| `user` | 普通用户 | 仅示例模块只读/基础权限（按种子绑定） |

种子管理员：`admin / 123456`（首次登录后修改）。
```

- [ ] **Step 8: 创建 `docs/development.md`**

````markdown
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
````

- [ ] **Step 9: 创建 `docs/deployment.md`**

````markdown
# 部署指南

> 阶段 6 落地 `deploy/` 模板后，本文件按实际文件校对补全。

## 组件

- `server`：GoFrame 后端（Go 编译为单二进制）
- `web`：Vben 构建产物（静态文件，Nginx 托管）
- MySQL 8（生产推荐）
- Redis（可选，用于 token 黑名单）

## Docker Compose（规划）

```bash
docker compose -f deploy/docker-compose.yml up -d --build
```

## 生产要点

1. 修改 `jwt.secret`（环境变量 `GF_JWT_SECRET`），设置 `jwt.cookieSecure: true`
2. `database.default.debug` 置 `false`；`logger.level` 按需调整
3. 关闭或限制 `/swagger`、`/api.json` 访问
4. `cors.allowOrigins` 收窄为实际前端域名
5. Nginx 将 `/api` 反代到后端 `:8000`，其余路径回退到前端 `index.html`
6. 首次部署执行 `db:init`（幂等），并修改默认管理员密码
7. 保留 `web/LICENSE` 等许可证文件随产物分发
````

- [ ] **Step 10: 创建 `docs/roadmap.md`**

```markdown
# 路线图

## 0.1.0（开发中，MVP 内核底座）

- [x] 仓库骨架：许可证与合规、文档体系、AI 协作约定、CI
- [ ] 后端底座：配置、中间件、JWT、RBAC、`db:init` 与模块种子
- [ ] 后端业务：认证、用户、角色、菜单、API、字典、示例文章
- [ ] 前端集成：Vben 裁剪为 `web-ele`、动态菜单路由、六个模块页面
- [ ] 测试：核心路径单测 + HTTP 冒烟
- [ ] 文档定稿与部署模板

## 后续计划（0.2+）

- 代码生成器（基于表结构生成后端模块与前端页面）
- 文件上传与对象存储
- 操作日志与登录日志
- 定时任务与消息通知
- 数据权限（行级）
- 多租户（可选开关）
- 插件机制
- 监控与系统信息面板

路线图调整时，请同步更新本文件与 `CHANGELOG.md`。
```

- [ ] **Step 11: 验证并提交**

Run:
```bash
cd /root/project/clavis && ls docs/*.md | wc -l && for f in docs/*.md; do test -s "$f" || exit 1; done && echo OK
```
Expected: 输出 `10`（docs 根目录 10 个 md），接着 `OK`。

```bash
cd /root/project/clavis && git add docs/*.md && git commit -m "docs: add docs skeleton"
```

---

### Task 6: 文档与约定检查脚本 `scripts/check-docs.mjs`

**Files:**
- Create: `scripts/check-docs.mjs`
- Test: 手动验证（运行脚本 + 制造错误验证能失败 + 修复）

- [ ] **Step 1: 创建 `scripts/check-docs.mjs`**

```js
#!/usr/bin/env node
/**
 * 文档与约定检查（CI docs-check 与本地 `node scripts/check-docs.mjs` 使用）。
 *
 * 约定（详见 docs/development.md 与 docs/superpowers/specs/2027-01-01-clavis-design.md §10.5、§12.5）：
 * - 只使用 Node 内置模块，无第三方依赖（Node >= 20.11，依赖 import.meta.dirname）。
 * - 检查项：
 *   1. 必需文档存在且非空
 *   2. Markdown 相对链接有效（逐行剥离围栏代码块与行内代码，忽略外链与锚点）
 *   3. 关键文件头部前 40 行含「约定」或 CONVENTION 注释（按 glob 匹配，文件不存在则跳过；测试文件除外）
 *   4. docs/permissions.md 权限码与 server/internal/bootstrap/seed/*.go 中的权限码一致（两者都存在时才检查）
 * - 新增必需文档 / 关键文件 glob / 检查项时，同步更新本文件与 docs/development.md。
 */

import { existsSync, readFileSync, readdirSync } from 'node:fs';
import { dirname, join, relative, resolve } from 'node:path';
import process from 'node:process';

const root = resolve(import.meta.dirname, '..');

const REQUIRED_FILES = [
  'README.md',
  'README.en.md',
  'CONTRIBUTING.md',
  'CHANGELOG.md',
  'AGENTS.md',
  'CLAUDE.md',
  '.github/copilot-instructions.md',
  'docs/architecture.md',
  'docs/extension.md',
  'docs/backend.md',
  'docs/frontend.md',
  'docs/configuration.md',
  'docs/database.md',
  'docs/permissions.md',
  'docs/development.md',
  'docs/deployment.md',
  'docs/roadmap.md',
];

// 说明：生成文件（dao/entity/do/service）不在此列表，由 "Code generated ... DO NOT EDIT" 标记约束；
// 测试文件（*_test.go、*.test.ts、*.spec.ts）不要求「约定」文件头。
const HEADER_CONVENTION_PATTERNS = [
  'server/internal/cmd/router.go',
  'server/internal/cmd/cmd.go',
  'server/internal/bootstrap/seed/seed.go',
  'server/internal/bootstrap/seed/seed_*.go',
  'server/api/*/v1/*.go',
  'server/internal/controller/*/*.go',
  'server/internal/logic/*/*.go',
  'server/internal/middleware/*.go',
  'server/internal/consts/code.go',
  'server/manifest/config/config.yaml',
  'server/manifest/sql/*.sql',
  'server/hack/config.yaml',
  'web/apps/web-ele/src/preferences.ts',
  'web/apps/web-ele/src/router/*.ts',
  'web/apps/web-ele/src/api/request.ts',
  'web/apps/web-ele/src/api/core/*.ts',
  'web/apps/web-ele/src/views/**/index.vue',
  'web/apps/web-ele/.env.*',
  'scripts/check-docs.mjs',
  '.github/workflows/ci.yml',
];

const errors = [];
const fail = (msg) => errors.push(msg);

// 1. 必需文件存在且非空
for (const rel of REQUIRED_FILES) {
  const abs = join(root, rel);
  if (!existsSync(abs)) {
    fail(`缺少必需文件: ${rel}`);
    continue;
  }
  if (readFileSync(abs, 'utf8').trim().length === 0) {
    fail(`必需文件为空: ${rel}`);
  }
}

// 遍历仓库一次，收集相对路径（posix 分隔符）
const SKIP_DIRS = new Set(['node_modules', '.git', 'dist', '.turbo']);
const allFiles = [];
const walk = (dir) => {
  for (const entry of readdirSync(dir, { withFileTypes: true })) {
    if (SKIP_DIRS.has(entry.name)) continue;
    const abs = join(dir, entry.name);
    if (entry.isDirectory()) walk(abs);
    else if (entry.isFile()) allFiles.push(relative(root, abs).split('\\').join('/'));
  }
};
walk(root);

// 2. Markdown 链接检查（逐行剥离围栏代码块与行内代码，忽略外链与锚点）
const FENCE_OPEN_RE = /^ {0,3}(`{3,}|~{3,})(.*)$/;
const stripInlineCode = (line) => line.replace(/``[^`]*``/g, '').replace(/`[^`]*`/g, '');
const stripCode = (text) => {
  const kept = [];
  let open = null;
  for (const line of text.split('\n')) {
    if (open) {
      const m = FENCE_OPEN_RE.exec(line);
      if (m && m[1][0] === open.char && m[1].length >= open.length && m[2].trim() === '') {
        open = null;
      }
      continue;
    }
    const m = FENCE_OPEN_RE.exec(line);
    if (m) {
      open = { char: m[1][0], length: m[1].length };
      continue;
    }
    kept.push(stripInlineCode(line));
  }
  return kept.join('\n');
};

const linkRe = /\[[^\]]*\]\(\s*(?:<([^>]+)>|([^)\s]+))(?:\s+["'][^"']*["'])?\s*\)/g;
const schemeRe = /^[A-Za-z][A-Za-z0-9+.-]*:/;
const decodePath = (p) => {
  try {
    return decodeURIComponent(p);
  } catch {
    return p;
  }
};
for (const rel of allFiles) {
  if (!rel.endsWith('.md')) continue;
  const file = join(root, rel);
  const raw = stripCode(readFileSync(file, 'utf8'));
  for (const m of raw.matchAll(linkRe)) {
    const target = (m[1] ?? m[2] ?? '').trim();
    if (!target || target.startsWith('#') || schemeRe.test(target) || target.startsWith('//')) continue;
    const hash = target.indexOf('#');
    const pathPart = decodePath(hash >= 0 ? target.slice(0, hash) : target);
    if (!pathPart) continue;
    const abs = pathPart.startsWith('/')
      ? resolve(root, pathPart.slice(1))
      : resolve(dirname(file), pathPart);
    if (!existsSync(abs)) fail(`失效链接: ${rel} -> ${target}`);
  }
}

// 3. 关键文件头「约定」注释（glob 匹配，文件存在时才检查）
const globToRegExp = (pattern) => {
  let re = '^';
  for (let i = 0; i < pattern.length; i++) {
    const ch = pattern[i];
    if (ch === '*') {
      if (pattern[i + 1] === '*') {
        re += '.*';
        i++;
      } else {
        re += '[^/]*';
      }
    } else if (/[.+?^${}()|[\]\\]/.test(ch)) {
      re += `\\${ch}`;
    } else {
      re += ch;
    }
  }
  return new RegExp(`${re}$`);
};
const headerMatchers = HEADER_CONVENTION_PATTERNS.map((p) => [p, globToRegExp(p)]);
for (const [pattern, re] of headerMatchers) {
  for (const rel of allFiles) {
    if (!re.test(rel)) continue;
    if (/_test\.go$|\.(test|spec)\.ts$/.test(rel)) continue;
    const head = readFileSync(join(root, rel), 'utf8').split('\n').slice(0, 40).join('\n');
    if (!/约定|CONVENTION/.test(head)) fail(`文件头缺少「约定」注释: ${rel}`);
  }
}

// 4. 权限码一致性（docs/permissions.md <-> seed/*.go），两者都存在且 seed 有非测试 .go 时才检查
const permsDoc = join(root, 'docs/permissions.md');
const seedDir = join(root, 'server/internal/bootstrap/seed');
const codeRe =
  /(?<![A-Za-z0-9_:-])[a-z][a-z0-9_-]*:[a-z0-9][a-z0-9_-]*:[a-z][a-z0-9_-]*(?![A-Za-z0-9_-])/g;
if (existsSync(permsDoc) && existsSync(seedDir)) {
  const seedSources = [];
  for (const entry of readdirSync(seedDir, { withFileTypes: true })) {
    if (!entry.isFile() || !entry.name.endsWith('.go') || entry.name.endsWith('_test.go')) continue;
    seedSources.push(readFileSync(join(seedDir, entry.name), 'utf8').replace(/\/\/[^\n]*/g, ''));
  }
  if (seedSources.length > 0) {
    const docCodes = new Set();
    for (const m of readFileSync(permsDoc, 'utf8').matchAll(codeRe)) docCodes.add(m[0]);
    const seedCodes = new Set();
    for (const src of seedSources) {
      for (const m of src.matchAll(codeRe)) seedCodes.add(m[0]);
    }
    for (const c of seedCodes) {
      if (!docCodes.has(c)) fail(`权限码未写入 docs/permissions.md: ${c}`);
    }
    for (const c of docCodes) {
      if (!seedCodes.has(c)) fail(`docs/permissions.md 中的权限码未在 seed 定义: ${c}`);
    }
  }
}

if (errors.length > 0) {
  console.error(`docs-check 失败（${errors.length} 项）：`);
  for (const e of errors) console.error(`  - ${e}`);
  process.exit(1);
}
console.log('docs-check 通过');
```

- [ ] **Step 2: 运行脚本，验证输出**

Run: `cd /root/project/clavis && node scripts/check-docs.mjs`
Expected: 此时仅有 1 项预期失败：`失效链接: CONTRIBUTING.md -> ./.github/PULL_REQUEST_TEMPLATE.md`（该模板由 Task 7 创建，创建后输出 `docs-check 通过`），退出码 1；不得有其他失败项。

- [ ] **Step 3: 制造一个错误验证脚本能失败（临时改动，验证后立即还原）**

Run:
```bash
cd /root/project/clavis && printf '\n[x](./not-exists.md)\n' >> README.md && node scripts/check-docs.mjs; echo "exit=$?"; git checkout -- README.md
```
Expected: 输出包含 `失效链接: README.md -> ./not-exists.md` 与 `exit=1`（其余失败项与 Step 2 相同）；`git checkout -- README.md` 恢复文件。

- [ ] **Step 4: 再次运行脚本确认结果并提交**

Run: `cd /root/project/clavis && node scripts/check-docs.mjs`
Expected: 仍只有 Step 2 列出的 1 项预期失败（Task 7 后全部通过）。

```bash
cd /root/project/clavis && git add scripts/check-docs.mjs && git commit -m "chore: add docs and conventions check script"
```

---

### Task 7: PR / Issue 模板与根 Makefile

**Files:**
- Create: `.github/PULL_REQUEST_TEMPLATE.md`
- Create: `.github/ISSUE_TEMPLATE/bug_report.yml`
- Create: `.github/ISSUE_TEMPLATE/feature_request.yml`
- Create: `Makefile`

- [ ] **Step 1: 创建 `.github/PULL_REQUEST_TEMPLATE.md`**

```markdown
## 变更说明

<!-- 这个 PR 做了什么、为什么 -->

## 检查清单

- [ ] 相关测试通过（命令：<填写>）
- [ ] 文档已同步更新（列出路径：<填写>）
- [ ] `CHANGELOG.md` 的 `Unreleased` 段已更新
- [ ] 无第三方 admin 框架的名称/文案/复制代码（设计 §1.1）
- [ ] 涉及接口/权限码/表结构时已更新 `docs/permissions.md` / `docs/database.md`
- [ ] 新增/修改的关键文件已写文件头「约定」注释（设计 §12.3）
- [ ] 若改动硬性约定，`AGENTS.md` 与 `docs/extension.md` 保持一致（设计 §12.5）
```

- [ ] **Step 2: 创建 `.github/ISSUE_TEMPLATE/bug_report.yml`**

```yaml
name: Bug 报告
description: 报告一个缺陷
labels: [bug]
body:
  - type: textarea
    id: what-happened
    attributes:
      label: 问题描述
      description: 发生了什么？期望结果与实际结果分别是什么？
    validations:
      required: true
  - type: textarea
    id: reproduce
    attributes:
      label: 复现步骤
      placeholder: |
        1. 执行 ...
        2. 打开 ...
        3. 看到 ...
    validations:
      required: true
  - type: input
    id: version
    attributes:
      label: 版本 / 提交
      placeholder: v0.1.0 / commit sha
    validations:
      required: true
  - type: dropdown
    id: area
    attributes:
      label: 影响范围
      options: [server, web, docs, deploy, 其他]
```

- [ ] **Step 3: 创建 `.github/ISSUE_TEMPLATE/feature_request.yml`**

```yaml
name: 功能建议
description: 提出新功能或改进
labels: [enhancement]
body:
  - type: textarea
    id: scenario
    attributes:
      label: 使用场景
      description: 你遇到了什么问题 / 想完成什么？
    validations:
      required: true
  - type: textarea
    id: proposal
    attributes:
      label: 建议方案
      description: 你期望如何实现（接口、页面、配置等）？
```

- [ ] **Step 4: 创建根 `Makefile`（注意使用 Tab 缩进）**

```makefile
.PHONY: docs-check license-check server-db-init server-dev server-test web-dev web-build

docs-check:
	node scripts/check-docs.mjs

license-check:
	test -s LICENSE
	test -s THIRD_PARTY_NOTICES.md
	grep -q "MIT License" LICENSE
	grep -q "GoFrame" THIRD_PARTY_NOTICES.md
	grep -q "Vben" THIRD_PARTY_NOTICES.md

server-db-init:
	cd server && go run main.go db:init

server-dev:
	cd server && go run main.go

server-test:
	cd server && go vet ./... && go test ./...

web-dev:
	cd web && pnpm dev:ele

web-build:
	cd web && pnpm check:type && pnpm build:ele
```

- [ ] **Step 5: 验证并提交**

Run: `cd /root/project/clavis && make docs-check && make license-check`
Expected: `docs-check 通过`；`license-check` 无输出且退出码 0。

```bash
cd /root/project/clavis && git add .github/PULL_REQUEST_TEMPLATE.md .github/ISSUE_TEMPLATE Makefile && git commit -m "chore: add PR/Issue templates and root Makefile"
```

---

### Task 8: CI workflow（license-check + docs-check）与阶段 1 收尾

**Files:**
- Create: `.github/workflows/ci.yml`
- Modify: `CHANGELOG.md`（如与当前状态不一致则补齐）

- [ ] **Step 1: 创建 `.github/workflows/ci.yml`（阶段 1 版本；后续阶段按计划追加 server / web job 与 web/LICENSE 校验）**

```yaml
# 约定（详见 docs/development.md）：
# - 本文件是 CI 唯一配置；检查项与本地命令一致（make license-check / node scripts/check-docs.mjs）
# - 改检查规则时同步更新 docs/development.md 与 PR 模板
# - 后续阶段在此追加 server / web job 与 web/LICENSE 校验
name: CI

on:
  push:
    branches: [main]
  pull_request:

permissions:
  contents: read

jobs:
  license-check:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - name: 校验许可证与声明文件
        run: make license-check

  docs-check:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-node@v4
        with:
          node-version: 24
      - name: 文档与约定检查
        run: node scripts/check-docs.mjs
```

- [ ] **Step 2: 本地复核全部阶段 1 检查**

Run:
```bash
cd /root/project/clavis && make license-check && make docs-check && git status --short
```
Expected: `license-check` 退出码 0；`docs-check 通过`；`git status --short` 仅显示 `.github/workflows/ci.yml` 为未跟踪（`?? .github/workflows/ci.yml`）。

- [ ] **Step 3: 提交**

```bash
cd /root/project/clavis && git add .github/workflows/ci.yml && git commit -m "ci: add license and docs check workflow"
```

- [ ] **Step 4: 阶段 1 完成标准核对（设计文档 §7 阶段 1）**

逐项确认（缺项则补齐后再提交）：
- [ ] 目录齐全：`README.md`、`README.en.md`、`CONTRIBUTING.md`、`CHANGELOG.md`、`AGENTS.md`、`CLAUDE.md`、`.github/copilot-instructions.md`、`LICENSE`、`THIRD_PARTY_NOTICES.md`、`docs/*.md`（10 份）、`scripts/check-docs.mjs`、`.github/workflows/ci.yml`、`Makefile`
- [ ] `make license-check` 与 `make docs-check` 通过
- [ ] `git log --oneline` 中存在本计划 Task 1–8 的提交，工作区干净（`git status --short` 为空）

---

## Self-Review 记录

- **Spec 覆盖**：设计 §9（LICENSE、THIRD_PARTY_NOTICES、web/LICENSE 的说明在阶段 4 随 web/ 引入补齐）、§10（文档体系 + CHANGELOG + PR 模板 + check-docs）、§12（AGENTS.md / CLAUDE.md / copilot-instructions + 文件头约定校验）、§7 阶段 1 全部覆盖。阶段 1 不引入 `web/`，故 CI 中 `web/LICENSE` 比对留到阶段 4 计划；`server`/`web` job 同样在后续阶段追加。
- **占位符检查**：无 TBD/TODO；docs 骨架含真实内容；后续阶段的校对已明确标注在对应文档顶部。
- **类型/名称一致性**：脚本中的路径与 `docs/*` 实际文件名、Makefile 目标名一致；权限码正则与 `docs/permissions.md` 完整码写法一致（规定不得使用 `a|b` 简写）。
