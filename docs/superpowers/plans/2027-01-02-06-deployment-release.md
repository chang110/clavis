# Stage 6 Deployment & Release Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 交付阶段 6 的部署模板与 0.1.0 发布收口：新增可实测的 `deploy/` Docker Compose 栈（MySQL 8 + 可选 Redis + 后端 + Nginx 前端）、静态部署校验与 CI，按实况重写部署文档、定稿中英文 README/CONTRIBUTING/路线图与设计说明，并把 `CHANGELOG.md` 的 `0.1.0` 内容归档发布。

**Architecture:** `deploy/Dockerfile.server` 用 Go 多阶段构建静态二进制并随镜像携带许可证与 `manifest/config/config.yaml`；`deploy/Dockerfile.web` 用 Node 多阶段构建 `web-ele` 产物并交由 Nginx 托管，`deploy/nginx.conf` 同源反代 `/api/` 到 `server:8000`、SPA 回退 `index.html`；`deploy/docker-compose.yml` 编排 `mysql`/`server`/`web` 与可选 `redis` profile，`server` 启动前先执行幂等的 `/app/clavis db:init`。新增 `scripts/check-deploy.mjs` 校验模板关键契约并在可用时执行 `docker compose config -q`，接入 `make deploy-check` 与 CI `docs-check` job；文档与 CHANGELOG 随任务同步。

**Tech Stack:** Docker 29 / Docker Compose v5、GoFrame v2（Go 1.25）、MySQL 8.4、Redis 7（可选）、Nginx 1.27、Node 22、pnpm 10.33.4、Node 校验脚本。

**Spec:** `docs/superpowers/specs/2027-01-01-clavis-design.md`（§3 仓库结构、§6.3 CI、§7 阶段 6、§9.3 分发注意、§10.1–§10.5 文档与 Gate）。

## Global Constraints

- 文档与 `CHANGELOG.md` 同提交；部署相关文档中的每条命令、示例都必须实际执行验证；临时产物一律放被忽略的 `server/tmp/`，结束后清理进程、容器、卷与临时 `.env`。
- 不得提交真实密钥；`deploy/.env.example` 只放明确的占位值，且 `GF_JWT_SECRET=change-me-in-production` 会被后端拒绝启动；`.env` 已被根 `.gitignore` 忽略。
- 生产镜像必须携带许可证：后端镜像与前端镜像都包含根 `LICENSE`、`THIRD_PARTY_NOTICES.md` 与 `web/LICENSE`；保留 `web/LICENSE` 原文与上游版权头，不引入第三方 admin 框架名称/文案。
- 不改动已发布的阶段 1–5 计划历史文件；新增计划与设计说明中仅补阶段 6 状态与部署模板事实。
- 前端约定版本 Node `^22.18.0 || ^24.0.0`、pnpm `10.33.4`；`.dockerignore` 不得忽略 `web/apps/web-ele/.env.development` / `.env.production` 与 `web/LICENSE`。
- 分支 `feat/deploy/release`；每任务先 `task-start`、完成后提交并 `task-done`，ledger 位于 `.superpowers/sdd/2027-01-02-06-deployment-release/`；验证命令：`make deploy-check`、`gofmt -l server`、`go vet ./...`、`go test ./... -count=1`、`go build ./...`、`web` 的 `npx -y pnpm@10.33.4 check:type` / `build:ele`、`node scripts/check-docs.mjs`、`make license-check`、`git diff --check`。

## Review Focus

- **密钥与默认值**：`docker compose` 缺少 `MYSQL_PASSWORD`/`GF_JWT_SECRET` 时应直接报错，示例占位值不能通过后端启动校验；文档必须要求生产 HTTPS 设置 `GF_JWT_COOKIESECURE=true`，并说明密码按字面值放入 MySQL DSN、不要 URL 编码（原生驱动不做 URL 解码），推荐用 hex 随机密码避免 Compose/.env 插值边界。
- **构建上下文与许可证**：`.dockerignore` 要排除 `node_modules`、`dist`、`server/tmp` 与各类 `.env` 覆盖文件，但必须保留 `.env.development`/`.env.production`、`manifest/config/config.yaml`、两份 `LICENSE` 与 notices；镜像内可读取这些文件。
- **Nginx 同源与 Cookie**：`/api/` 原样转发到 `server:8000`（保持 `/api/v1/auth` 刷新 Cookie Path），不缓存 `index.html`，不对外暴露 `/api.json`/`/swagger`；`client_max_body_size`、请求头与 404 行为有明确配置。
- **启动顺序与幂等**：`mysql` 健康检查通过后 `server` 才启动；`db:init` 失败阻止服务进程继续启动；首次启动有 47 条 API 路由同步与默认角色绑定；重复 `up`/重启不重复种子与接口；`web` 等 `server` 健康后再启动。
- **新人走查**：全新克隆后按 README 的本地步骤（含 JWT 密钥）能初始化、启动、冒烟；按部署文档的 Compose 步骤能构建并访问登录/首页；所有文档无「阶段 6 落地/开发中/后续阶段」过期表述，`0.1.0` 归档与 `Unreleased` 结构合法。

---

## Task 1: Deployment templates, static checks and deployment guide

**Files:**
- Create: `deploy/docker-compose.yml`（`mysql`、`server`、`web` 与 `profiles: ["redis"]` 的 `redis`；命名卷 `mysql_data`/`redis_data`）。
- Create: `deploy/Dockerfile.server`（`golang:1.25-alpine` 构建 → `alpine:3.20` 运行，复制二进制与 `manifest/`、许可证目录 `/app/licenses/`；`ENTRYPOINT ["/app/clavis"]`）。
- Create: `deploy/Dockerfile.web`（`node:22-alpine` 安装 pnpm 10.33.4、`pnpm install --frozen-lockfile`、`pnpm build:ele` → `nginx:1.27-alpine`，复制 `deploy/nginx.conf`、`apps/web-ele/dist` 与 `/usr/share/nginx/html/licenses/` 下的根 `LICENSE`、`THIRD_PARTY_NOTICES.md`、`web/LICENSE`）。
- Create: `deploy/nginx.conf`（80 端口，root `/usr/share/nginx/html`，`location /api/` 反代 `http://server:8000` 并保留 URI、`try_files $uri $uri/ /index.html`、hashed 静态资源缓存、`index.html` no-cache、`client_max_body_size 10m`）。
- Create: `deploy/.env.example`（`MYSQL_ROOT_PASSWORD`、`MYSQL_DATABASE=clavis`、`MYSQL_USER=clavis`、`MYSQL_PASSWORD`、`GF_JWT_SECRET`、`HTTP_PORT=8080`、`GF_JWT_COOKIESECURE=false`、`GF_CORS_ALLOWORIGINS=http://localhost:5777,http://127.0.0.1:5777`、`GF_REDIS_ADDRESS=`、`TZ=Asia/Shanghai`）。
- Create: `.dockerignore`（排除 `.git`、`.github`、`.superpowers`、`docs`、`server/tmp`、`server/clavis.db*`、`node_modules`/`dist`/`.turbo`/`.vite`、`deploy/.env`、`**/.env`、`**/.env.local`、`**/.env.*.local`；不得排除 `.env.development`/`.env.production`）。
- Create: `scripts/check-deploy.mjs`（静态校验下列文件存在且含关键契约，并在检测到 `docker compose` 时用 `deploy/.env.example` 执行 `docker compose -f deploy/docker-compose.yml --env-file deploy/.env.example config -q`；缺少 docker 时打印跳过但静态校验仍须通过）。
- Modify: `Makefile`（新增 `.PHONY` 目标 `deploy-check`：`node scripts/check-deploy.mjs`）。
- Modify: `.github/workflows/ci.yml`（`docs-check` job 在文档检查后新增运行 `make deploy-check`；更新头部约定注释）。
- Modify: `docs/deployment.md`（按实际模板重写：组件与端口、前置条件、用 `deploy/.env.example` 生成 `deploy/.env`、`docker compose` 启动/查看日志/停止/清理、可选 Redis profile、生产环境变量表（含 `GF_` 名称、`GF_JWT_COOKIESECURE`、MySQL DSN 密码按字面值且不做 URL 编码）、首次 `db:init` 自动执行与重复幂等、默认管理员修改密码、HTTPS 下 Nginx/TLS 注意、升级/回滚/备份（`mysqldump`、卷备份、镜像版本与 `db:init`）、许可证随镜像分发说明、常见故障）。
- Modify: `CHANGELOG.md` 的 `Unreleased` 段（Added 部署模板与校验、Changed 部署文档；待 Task 2 归档发布）。

**Interfaces:**
- Compose 服务名：`mysql`、`server`、`web`、可选 `redis`；健康检查后 `web` 经 `${HTTP_PORT:-8080}` 暴露，容器内 Nginx 监听 80 并把 `/api/` 转发到 `server:8000`。
- `server` 环境变量：`GF_SERVER_ADDRESS=:8000`、`GF_DATABASE_DEFAULT_LINK=mysql:${MYSQL_USER}:${MYSQL_PASSWORD}@tcp(mysql:3306)/${MYSQL_DATABASE}?loc=Local&parseTime=true&charset=utf8mb4`、`GF_DATABASE_DEFAULT_DEBUG=false`、`GF_JWT_SECRET`、`GF_JWT_COOKIESECURE`、`GF_REDIS_ADDRESS`、`GF_CORS_ALLOWORIGINS`；`docker compose` 对 `MYSQL_ROOT_PASSWORD`、`MYSQL_PASSWORD`、`GF_JWT_SECRET` 使用 `${VAR:?提示}` 必填校验。
- `check-deploy.mjs` 验收规则：上述 6 个部署文件、`.dockerignore`、`Makefile`/CI 接入存在；compose 含服务与必需环境变量、`profiles: ["redis"]`、健康检查、卷；Dockerfile 含多阶段与许可证/配置文件复制；Nginx 含 `proxy_pass http://server:8000`、`try_files ... /index.html`、`location /api/`；`.env.example` 不含除占位值外的真实密钥类型值；成功退出 0，失败打印每个失败项并退出 1。

**Steps:**
- [ ] Step 1: 先创建 `scripts/check-deploy.mjs` 并运行 `node scripts/check-deploy.mjs`，确认因缺少 `deploy/` 文件与 `.dockerignore` 失败（RED），记录失败摘要。
- [ ] Step 2: 创建 `deploy/` 全部文件、`.dockerignore`、`Makefile` 目标与 CI 步骤；运行 `node scripts/check-deploy.mjs` 与 `docker compose -f deploy/docker-compose.yml --env-file deploy/.env.example config -q`，均通过（GREEN）。
- [ ] Step 3: 重写 `docs/deployment.md` 并更新 `CHANGELOG.md` 的 `Unreleased`；运行 `node scripts/check-docs.mjs`、`make license-check`、`make deploy-check`、`git diff --check`。
- [ ] Step 4: Commit：`feat(deploy): add compose stack templates and deployment guide`。

---

## Task 2: Finalize 0.1.0 documentation and release notes

**Files:**
- Modify: `README.md`、`README.en.md`（去掉 0.1.0「开发中」与部署「阶段 6 落地」口径；补 Docker Compose 快速开始与本地从零步骤（明确 `cp server/.env.example server/.env` 并填写 `GF_JWT_SECRET`，或导出 `GF_JWT_SECRET`）；文档索引补部署/路线图；功能与检查清单按实况；保持致谢与许可证）。
- Modify: `docs/development.md`（前置条件补 Docker Compose 部署走查入口；CI 表更新 `docs-check` 同时运行 `scripts/check-deploy.mjs`；命令表补 `make deploy-check`；FAQ 说明端口占用用 `GF_SERVER_ADDRESS=127.0.0.1:18000` 覆盖与 8000 默认值的实况）。
- Modify: `docs/configuration.md`（配置表/部署环境变量说明补 `GF_JWT_COOKIESECURE`、`GF_JWT_ACCESSEXPIRE`/`GF_JWT_REFRESHEXPIRE`/`GF_JWT_COOKIENAME`、`GF_APP_SYNCAPIONSTART` 等由 `ApplyEnvOverrides` 生成的可覆盖项或明确指向 `deploy/.env.example` 与 `server/.env.example`；说明 Compose 密码按字面值传递且不要 URL 编码）。
- Modify: `docs/roadmap.md`（`0.1.0` 标为已发布并勾选阶段 6 条目；后续计划保持未勾）。
- Modify: `CONTRIBUTING.md`（补部署模板改动要求：跑 `make deploy-check`、同步 `docs/deployment.md` 与模板、不要提交 `.env`；完整提交/PR/文档规则）。
- Modify: `AGENTS.md`（常用命令表补 `make deploy-check`；提交前检查清单补部署模板检查；目录/技术栈描述保持与实况一致，同步 `CLAUDE.md` 无需改动除非引用过期）。
- Modify: `docs/superpowers/specs/2027-01-01-clavis-design.md`（§3 树补 `deploy/Dockerfile.web`、`deploy/.env.example` 与 `scripts/check-deploy.mjs`，compose 注释含 `web`；§6.3 补 docs-check 运行部署模板检查；§7 表后补阶段 6 已落地说明（模板、文档、实测走查与发布）；§10.5 补部署模板校验；§10.2 如需同步文档清单）。
- Modify: `CHANGELOG.md`（将当前 `Unreleased` 全部内容移入 `## [0.1.0] - 2027-01-02`，新增阶段 6 Added/Changed/Fixed 条目；保留新的空 `## [Unreleased]` 段；确保无重复/矛盾，Keep a Changelog 结构合法）。
- Modify: 仅在发现过期内容时修订 `docs/extension.md`、`docs/architecture.md`、`docs/database.md`、`docs/permissions.md`、`docs/backend.md`、`docs/frontend.md`、`web/README.md`；阶段 1–5 历史计划不改。

**Interfaces:**
- 本地从零命令（README 必须与实测一致）：`cd server && go run main.go db:init && go run main.go`（`server/.env` 需设置 ≥32 字节 `GF_JWT_SECRET`）；前端 `cd web && npx -y pnpm@10.33.4 install --frozen-lockfile && npx -y pnpm@10.33.4 dev:ele`；部署 `cp deploy/.env.example deploy/.env` 后编辑必填项，`docker compose -f deploy/docker-compose.yml up -d --build`。
- CI `docs-check` 步骤顺序：`node scripts/check-docs.mjs` → `make deploy-check`。

**Steps:**
- [ ] Step 1: 全仓检索过期标记 `grep -RIn -E '开发中|阶段 6|后续阶段|待补|TODO|尚未|规划' README.md README.en.md CONTRIBUTING.md AGENTS.md CLAUDE.md docs deploy web/README.md`，逐条修订活跃文档（历史计划与已知限制/未来路线图除外）。
- [ ] Step 2: 对照 `server/manifest/config/config.yaml`、`server/.env.example`、`deploy/.env.example`、`web/package.json`、`Makefile`、`.github/workflows/ci.yml` 校准文档命令、默认值、端口、版本、CI 表。
- [ ] Step 3: 更新上述文档并归档 `CHANGELOG.md` 为 `0.1.0`；保留空 `Unreleased`。
- [ ] Step 4: 运行 `node scripts/check-docs.mjs`、`make license-check`、`make deploy-check`、`git diff --check`；确认活跃文档无过期口径。
- [ ] Step 5: Commit：`docs: finalize 0.1.0 release documentation`。

---

## Task 3: Clean-clone and Docker Compose walkthrough, record and final verification

**Files:**
- Modify: `docs/superpowers/plans/2027-01-02-06-deployment-release.md`（补「实际走查结果」：环境、端口、命令、输出摘要、通过/失败项、修复与清理）。
- Modify: `docs/superpowers/specs/2027-01-01-clavis-design.md` 或 `docs/deployment.md`（仅当走查发现文档与实况不符时同步修正）。
- Modify: `CHANGELOG.md`（仅需补走查发现/修复时；不重复堆叠）。

**Steps:**
- [ ] Step 1: 在 `server/tmp/` 内创建当前分支的干净克隆（`git clone` 到被忽略目录），按 README 本地步骤实测：配置 `server/.env`（≥32 字节随机 `GF_JWT_SECRET`）、连续两次 `go run main.go db:init`（第二次无 INSERT）、以 `GF_SERVER_ADDRESS=127.0.0.1:18000` 启动（8000 被占用时）并确认日志同步 47 条路由，运行 `BASE_URL=http://127.0.0.1:18000 bash server/hack/smoke.sh` 输出 `SMOKE OK`，日志无 500；停止进程并删除临时克隆。
- [ ] Step 2: 在仓库内创建 `deploy/.env`（由 `.env.example` 复制并填入测试用强密码、≥32 字节随机 `GF_JWT_SECRET`、`HTTP_PORT=18080`、`GF_JWT_COOKIESECURE=false`），构建并启动 Compose 栈（本地网络受限时可 `docker build --network=host --build-arg HTTP_PROXY= --build-arg HTTPS_PROXY= --build-arg http_proxy= --build-arg https_proxy= -f deploy/Dockerfile.server -t clavis-server:local .` 与对应 `Dockerfile.web` 后 `docker compose ... up -d --no-build`，将实际方式记入走查结果）；确认 `mysql`/`server`/`web` 健康，首启日志 47 条 API 同步。
- [ ] Step 3: 通过 Nginx 入口验证：`curl -fsS http://127.0.0.1:18080/` 返回前端 HTML；`POST http://127.0.0.1:18080/api/v1/auth/login`（admin/123456）返回 200 与 access token + refresh Cookie；带 token 请求 `/api/v1/system/stats`、`/api/v1/menu/all` 成功；通过 Nginx 创建并删除一篇测试文章；用 Playwright 打开 `http://127.0.0.1:18080/auth/login` 登录并确认首页渲染、无控制台错误/500；确认 `/api.json` 与 `/swagger` 经 Nginx 不可直接访问（404/非 200）。
- [ ] Step 4: 验证幂等与可选 Redis：重启 `server` 服务（`docker compose ... restart server`）确认 `db:init` 无重复且登录仍成功；用 `--profile redis` 与 `GF_REDIS_ADDRESS=redis:6379` 启动后确认 `redis` 健康、登录/登出正常；检查镜像内许可证路径存在（`docker run --rm --entrypoint sh clavis-server:local -c 'ls /app/licenses /app/licenses/web'` 与 web 镜像对应 `/usr/share/nginx/html/licenses`）。
- [ ] Step 5: 清理：`docker compose -p clavis -f deploy/docker-compose.yml --env-file deploy/.env down -v`（包含 `--profile redis` 时一并清理），删除 `deploy/.env` 与临时克隆/脚本，确认 18080/18000/5777 无残留监听；不得删除仓库跟踪文件。
- [ ] Step 6: 记录实际走查结果到计划文件（必要时同步设计说明/部署文档/CHANGELOG 并提交修复），Commit：`docs: record stage 6 deployment walkthrough`；随后运行最终全量验证：`make deploy-check`、`gofmt -l server`、`cd server && go vet ./... && go test ./... -count=1 && go build ./...`、`cd web && npx -y pnpm@10.33.4 check:type && npx -y pnpm@10.33.4 build:ele`、`node scripts/check-docs.mjs`、`make license-check`、`git diff --check`；确认工作区干净。

## 实际走查结果（阶段 6）

- 环境：Docker Engine 29.10.2 / Docker Compose v5.8.1；基础镜像 `mysql:8.4.2`、`redis:7-alpine`、`golang:1.25-alpine`、`node:22-alpine`、`nginx:1.27-alpine`、`alpine:3.20` 已预拉取。宿主机 `8000` 被外部占用，干净克隆本地启动用 `18000`；Compose 映射 `HTTP_PORT=18080`。
- Step 1 干净克隆（`server/tmp/t3-clean-clone`，临时 SQLite）：按 README 配置 `server/.env`；`go run main.go db:init` 连续两次均输出 `DDL 执行完成：driver=sqlite statements=18`，第二次日志无 INSERT；启动日志 `接口同步完成，新增 47 条路由`；`BASE_URL=http://127.0.0.1:18000 bash server/hack/smoke.sh` 输出 `SMOKE OK: 登录成功；权限码包含 system:user:list；示例文章 total=3；已创建并删除测试文章 id=4`；后端日志无 500。
- Step 2 构建与启动：`deploy/.env` 由 `.env.example` 生成（随机数据库密码与 `GF_JWT_SECRET`、`HTTP_PORT=18080`、`GF_JWT_COOKIESECURE=false`、chmod 600），按 README 直接执行 `docker compose ... up -d --build` 构建 `clavis-server:latest` 与 `clavis-web:latest`（web 构建约 225s，pnpm 下载依赖后 11 tasks 成功，dist.zip 834134 bytes）。首启日志 `DDL 执行完成：driver=mysql statements=10`、`接口同步完成，新增 47 条路由`，mysql/server/web 均 healthy。
- 走查发现并修复 4 个部署缺陷（包含在本次 `deploy/` 与 `scripts/check-deploy.mjs` 改动中）：
  1. `deploy/docker-compose.yml` 入口：镜像 `ENTRYPOINT` 为 `/app/clavis`，原 `command: ["sh","-c",...]` 拼接后容器报 `ERROR: command "sh" not found for command "main"` 并重启循环；改为 `entrypoint: ["/bin/sh", "-c"]` + `command: ["/app/clavis db:init && exec /app/clavis"]`，`check-deploy.mjs` 增加组合正则校验。
  2. `deploy/docker-compose.yml` 健康检查：容器内注入的 `HTTP_PROXY` 使 `wget http://127.0.0.1...` 被转发到代理并返回 404（health 日志 `wget: server returned error: HTTP/1.1 404 Not Found`）；server/web healthcheck 的 `wget` 增加 `-Y off`，`check-deploy.mjs` 增加断言。
  3. `deploy/nginx.conf` 上游解析：静态 `proxy_pass http://server:8000` 在启动时解析一次 IP，`docker compose up -d` 重建 server（如启用 Redis/升级）后 web 仍连旧 IP，经 Nginx 登录返回 502；改为 `resolver 127.0.0.11 valid=10s ipv6=off;` + `set $api_upstream http://server:8000;` + `proxy_pass $api_upstream;`，`check-deploy.mjs` 断言三项。修复后只 `--force-recreate server`（不重建 web）登录经 Nginx 返回 200。
  4. `deploy/Dockerfile.server`、`deploy/Dockerfile.web`：删除未使用的 `# syntax=docker/dockerfile:1`，避免 BuildKit 拉取 `docker-image://docker.io/docker/dockerfile:1` 失败（`DeadlineExceeded: context deadline exceeded`）导致网络受限环境无法构建；两个 Dockerfile 仅用标准指令，重新构建验证通过。
- Step 3 经 Nginx 入口验收：`GET /` 200 且含 `<div id="app">`；`/api.json`、`/swagger`、`/swagger/` 均 404；`POST /api/v1/auth/login`（admin/123456）200（access token 长度 304、Set-Cookie `clavis_refresh_token`）；带 token `GET /api/v1/system/stats` 与 `GET /api/v1/menu/all` 200/code=0；经 Nginx 创建并删除文章 id=4 成功；Playwright 经 `http://127.0.0.1:18080/auth/login` 登录后 URL 为 `/auth/login#/dashboard/index`，标题 `DashboardHome - Clavis`，首页统计 用户数 1 / 角色数 3 / 菜单数 37 / API 数 47 / 文章数 3，`consoleErrors=[]`、`http500=[]`。
- Step 4 幂等与 Redis 验收通过：`docker compose ... restart server` 前后业务表计数一致（cl_user/cl_role/cl_menu/cl_api/cl_role_api/cl_example_article = 1/3/37/47/55/4），重启日志 `DDL ... statements=10`、`接口同步完成，新增 0 条路由`、`started listening`，重启后登录 200。启用 `--profile redis` 与 `GF_REDIS_ADDRESS=redis:6379` 后 redis/server healthy；登录 200、登出 200，旧 access token 再访 `/system/stats` 返回 401/40100，Redis 黑名单写入 2 个 key（前缀 `clavis:jwt:blacklist:`）。许可证路径确认：server 镜像 `/app/licenses/{LICENSE,THIRD_PARTY_NOTICES.md,web/LICENSE}`；web 镜像 `/usr/share/nginx/html/licenses/{LICENSE,THIRD_PARTY_NOTICES.md,web/LICENSE}`。
- Step 5 清理完成：`docker compose ... --profile redis down -v` 删除容器、网络与 `clavis_mysql_data`/`clavis_redis_data` 卷；删除 `deploy/.env`、临时克隆、日志与走查脚本；确认 `18080`/`18000`/`5777` 无监听、无残留 clavis 容器/卷。
- Step 6 最终验证（提交前执行，全部通过）：`make deploy-check`（静态检查含 compose config）、`gofmt -l server` 无输出、`go vet ./...`、`go test ./... -count=1`、`go build ./...`、web `npx -y pnpm@10.33.4 check:type` 与 `build:ele`、`node scripts/check-docs.mjs`、`make license-check`、`git diff --check`；确认工作区干净。
