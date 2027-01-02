# Clavis

Clavis 是一个开源的中后台管理框架：后端基于 [GoFrame v2](https://github.com/gogf/gf)，前端基于 [Vue Vben Admin 5](https://github.com/vbenjs/vue-vben-admin)（Element Plus）。

> 当前版本 `0.1.0`（2027-01-02 发布，见 [CHANGELOG.md](./CHANGELOG.md) 与 [docs/roadmap.md](./docs/roadmap.md)）。

## 特性

- 认证：JWT access token + HttpOnly Cookie refresh token，支持刷新轮换、并发重放防护与登出拉黑（Redis 可选）
- 授权：自实现 RBAC（用户 → 角色 → 菜单/按钮权限码、API 权限），受保护接口默认拒绝未登记路由（fail-closed）
- 菜单与路由：后端菜单树驱动前端动态路由，Vben `accessMode: 'backend'`
- 系统模块：用户、角色、菜单、API、字典、统计；另含示例文章模块
- 前端界面：Vben 5.7 裁剪为单应用 `web-ele`（Element Plus），含登录、首页统计与用户/角色/菜单/接口/字典/文章管理页面
- 数据库：MySQL 8 为主，SQLite 可选（本地开箱与测试）
- 部署模板：`deploy/` 提供 Docker Compose 栈（MySQL 8 + 可选 Redis + server + Nginx web）、多阶段镜像构建与部署校验 `make deploy-check`
- 工程规范：扩展流程、文档同步、许可证合规、CI（后端 + 前端 + 文档/许可证/部署模板检查）、AI 协作约定（`AGENTS.md`）

## 技术栈

| 层 | 技术 |
|---|---|
| 后端 | Go（≥ 1.25）、GoFrame v2、MySQL 8 / SQLite |
| 前端 | Vue 3、Vite、TypeScript、Element Plus、Vue Vben Admin 5.7.0、pnpm 10.33.4（Node ^22.18.0 或 ^24.0.0） |
| 部署 | Docker Engine + Docker Compose v2、MySQL 8.4、Redis 7（可选）、Nginx 1.27 |

## 目录结构

```
clavis/
├── server/         # GoFrame 后端
├── web/            # Vue Vben Admin 5.7（裁剪版，Element Plus）
├── deploy/         # Docker Compose 栈、Dockerfile、Nginx 配置与 .env.example
├── docs/           # 开发文档（见下方文档索引）
├── scripts/        # 文档、部署模板与约定检查脚本
├── AGENTS.md       # AI 协作约定（唯一权威）
├── CONTRIBUTING.md # 贡献指南
└── CHANGELOG.md    # 变更记录
```

## 快速开始

> 本地开发需要 Go ≥ 1.25、Node ^22.18.0 或 ^24.0.0、pnpm 10.33.4；默认使用 SQLite，无需安装 MySQL。

### 本地从零启动

```bash
# 后端（仓库根）：准备环境变量并初始化 SQLite 数据库
cp server/.env.example server/.env
# 编辑 server/.env，把 GF_JWT_SECRET 改为至少 32 字节的随机值（openssl rand -hex 32）
cd server
go run main.go db:init
go run main.go

# 前端（另一个终端，仓库根）
cd web
npx -y pnpm@10.33.4 install --frozen-lockfile
npx -y pnpm@10.33.4 dev:ele
```

也可以不创建 `server/.env`，改用 `export GF_JWT_SECRET=$(openssl rand -hex 32)`（`GF_JWT_SECRET` 为空、过短或为公开占位值时后端拒绝启动）。

后端地址 http://127.0.0.1:8000（接口前缀 `/api/v1`，OpenAPI 在 `/api.json` 与 `/swagger`），前端 http://localhost:5777（开发代理 `/api` → `http://127.0.0.1:8000`）。

默认管理员：`admin / 123456`（首次登录后请修改）。

冒烟测试：初始化并启动后端后执行 `bash server/hack/smoke.sh`（依赖 `curl` 与 `node` 或 `python3`）。前端检查：`cd web && npx -y pnpm@10.33.4 check:type && npx -y pnpm@10.33.4 build:ele`。

### Docker Compose 部署

```bash
cp deploy/.env.example deploy/.env
# 编辑 deploy/.env：替换 MYSQL_ROOT_PASSWORD、MYSQL_PASSWORD，并把 GF_JWT_SECRET 改为 openssl rand -hex 32 的随机值
docker compose -f deploy/docker-compose.yml --env-file deploy/.env up -d --build
```

启动后访问 http://127.0.0.1:8080（`HTTP_PORT` 可改）；首次启动自动执行幂等 `db:init`，默认管理员同为 `admin / 123456`。生产 HTTPS、可选 Redis、升级回滚与备份见 [部署指南](./docs/deployment.md)。

## 检查清单

```bash
# 后端
cd server && go vet ./... && go test ./... && go build ./...
# 前端
cd web && npx -y pnpm@10.33.4 check:type && npx -y pnpm@10.33.4 build:ele
# 文档、部署模板与许可证（仓库根）
node scripts/check-docs.mjs
make deploy-check
make license-check
```

## 文档

| 文档 | 说明 |
|---|---|
| [架构说明](./docs/architecture.md) | 总体架构、中间件链、鉴权链路、前端架构 |
| [扩展指南](./docs/extension.md) | 新增 API / 模块 / 页面 / 权限码 / 配置 / 错误码 |
| [后端开发](./docs/backend.md) | 分层约定、代码生成命令 |
| [前端开发](./docs/frontend.md) | 前端目录、页面与 API、权限码、开发命令 |
| [配置说明](./docs/configuration.md) | 配置项与环境变量、前端环境变量与代理 |
| [数据库](./docs/database.md) | 表结构与关系 |
| [权限模型](./docs/permissions.md) | RBAC 模型与权限码清单 |
| [本地开发](./docs/development.md) | 环境、启动、测试、CI、常用命令 |
| [部署指南](./docs/deployment.md) | Docker Compose 部署、生产环境变量、Nginx/HTTPS、升级与备份 |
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
