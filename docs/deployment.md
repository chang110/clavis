# 部署指南

> 适用版本：0.1.0。`deploy/` 提供可直接使用的 Docker Compose 编排、后端/前端镜像构建文件与 Nginx 反代配置；以下命令均在仓库根目录执行。

## 组件与端口

| 服务 | 构建/镜像 | 对外端口 | 说明 |
|---|---|---|---|
| `web` | `deploy/Dockerfile.web`（Node 22 构建 → Nginx 1.27） | 宿主机 `${HTTP_PORT:-8080}` → 容器 `80` | 托管前端静态产物，同源反代 `/api/` 到 `server:8000` |
| `server` | `deploy/Dockerfile.server`（Go 1.25 构建 → Alpine 3.20） | 仅 Compose 内部 `:8000` | GoFrame 后端；启动前自动执行 `db:init` |
| `mysql` | `mysql:8.4.2` | 仅 Compose 内部 `:3306` | 生产数据库；命名卷 `mysql_data` |
| `redis` | `redis:7-alpine` | 仅 Compose 内部 `:6379` | 可选（`redis` profile）；配置后 JWT 黑名单使用 Redis |

本地开发（不用容器）仍是后端 `:8000`、前端开发服务器 `:5777`，见 [development.md](./development.md)。

## 前置条件

- Docker Engine 与 Docker Compose v2（确认：`docker compose version`）；首次构建或缺失基础镜像时需要能访问镜像源与 Go/npm 依赖源。
- 基础镜像：`golang:1.25-alpine`、`alpine:3.20`、`node:22-alpine`、`nginx:1.27-alpine`、`mysql:8.4.2`、`redis:7-alpine`（未启用 Redis 时可不拉取）。
- 一个至少 32 字节的随机 JWT 密钥：`openssl rand -hex 32`。

## Docker Compose 快速开始

1. 生成环境文件并替换必填项（`deploy/.env` 已被 `.gitignore` 忽略，禁止提交真实密钥）：

   ```bash
   cp deploy/.env.example deploy/.env
   # 编辑 deploy/.env：替换 MYSQL_ROOT_PASSWORD、MYSQL_PASSWORD，并把 GF_JWT_SECRET 改成 openssl rand -hex 32 的输出
   ```

   `docker compose` 对 `MYSQL_ROOT_PASSWORD`、`MYSQL_PASSWORD`、`GF_JWT_SECRET` 做必填校验（缺少会立即报错）；`GF_JWT_SECRET=change-me-in-production` 会被后端拒绝启动。

2. 构建并启动：

   ```bash
   docker compose -f deploy/docker-compose.yml --env-file deploy/.env up -d --build
   docker compose -f deploy/docker-compose.yml --env-file deploy/.env ps
   ```

   `mysql` 健康后 `server` 启动，先执行 `/app/clavis db:init`（幂等建表 + 种子 + 启动时 API 同步），健康后再启动 `web`。

3. 访问：浏览器打开 `http://127.0.0.1:8080`（或 `deploy/.env` 的 `HTTP_PORT`），默认管理员 `admin / 123456`。首次登录后请立即修改管理员密码并替换默认种子口令环境。

4. 查看日志与停止：

   ```bash
   docker compose -f deploy/docker-compose.yml --env-file deploy/.env logs -f server
   docker compose -f deploy/docker-compose.yml --env-file deploy/.env down
   # 仅清理容器与网络；加 -v 会同时删除 mysql_data/redis_data 卷（数据不可恢复，谨慎执行）
   ```

## 环境变量（`deploy/.env`）

| 变量 | 必填 | 默认/示例 | 说明 |
|---|---|---|---|
| `MYSQL_ROOT_PASSWORD` | 是 | `change-me-root-password`（占位） | MySQL root 密码，仅容器内使用 |
| `MYSQL_DATABASE` | 否 | `clavis` | 数据库名 |
| `MYSQL_USER` | 否 | `clavis` | 应用数据库用户 |
| `MYSQL_PASSWORD` | 是 | `change-me-db-password`（占位） | 应用数据库用户密码；Compose 直接拼入 `GF_DATABASE_DEFAULT_LINK`，建议使用 `openssl rand -hex 24` 生成仅含字母数字的密码；如密码含 `@ : / ?` 等字符，需按 MySQL DSN 规则做 URL 编码并同步 `MYSQL_PASSWORD` |
| `GF_JWT_SECRET` | 是 | `change-me-in-production`（会被拒绝） | JWT 签名密钥，至少 32 字节；用 `openssl rand -hex 32` 生成 |
| `HTTP_PORT` | 否 | `8080` | 宿主机映射到 `web` 容器 80 的端口 |
| `GF_JWT_COOKIESECURE` | 否 | `false` | 经 HTTPS/TLS 访问时必须设为 `true`；纯 HTTP 本地试用保持 `false` |
| `GF_CORS_ALLOWORIGINS` | 否 | `http://localhost:5777,http://127.0.0.1:5777` | 允许携带 Cookie 的跨域来源（逗号分隔）；同源经 Nginx 访问通常不需要改，若前端独立域名访问后端需显式列出实际域名，不能用 `*` 携带 credentials |
| `GF_REDIS_ADDRESS` | 否 | 空 | 空时 JWT 黑名单使用进程内 gcache；启用 Redis 时设为 `redis:6379` |
| `TZ` | 否 | `Asia/Shanghai` | MySQL/server 容器时区 |

Compose 为 `server` 注入的关键配置：

- `GF_SERVER_ADDRESS=:8000`；`GF_DATABASE_DEFAULT_DEBUG=false`；`GF_DATABASE_DEFAULT_LINK` 由 `MYSQL_USER`/`MYSQL_PASSWORD`/`MYSQL_DATABASE` 组装为 `mysql:<user>:<password>@tcp(mysql:3306)/<db>?loc=Local&parseTime=true&charset=utf8mb4`。
- 其他配置项（`jwt.accessExpire`、`jwt.refreshExpire`、`jwt.cookieName`、`redis.address`、`app.syncApiOnStart` 等）对应 `GF_` + 配置路径大写、点换下划线，完整规则见 [configuration.md](./configuration.md)。

## 可选 Redis

默认使用内存黑名单（进程重启后已吊销 token 记录会丢失）。需要跨重启保留吊销记录时启用 `redis` profile：

```bash
# 在 deploy/.env 中设置：
# GF_REDIS_ADDRESS=redis:6379
docker compose -f deploy/docker-compose.yml --env-file deploy/.env --profile redis up -d
```

启用后登录、刷新、登出会使用 Redis 记录 jti 黑名单（`SET NX EX`）；`redis_data` 卷使用 AOF 持久化。注意 Redis 连接异常时登出/刷新等操作会返回错误，不静默放行。

## 首次启动、初始化与默认账号

- `server` 容器的启动命令是 `/app/clavis db:init && exec /app/clavis`：每次启动先执行幂等 DDL 与种子（第二次执行不会重复数据），再启动 HTTP 服务；`db:init` 失败会退出容器，不会带病监听。
- `app.syncApiOnStart=true`（默认）会在路由绑定完成后、监听前补齐 `cl_api` 缺失路由（当前版本 47 条）并确保默认角色 API 绑定；同步失败阻止启动。
- 内置角色：`super_admin`、`admin`、`user`；默认管理员 `admin / 123456` 仅用于首次登录。请在后台修改密码，并禁止在生产保留默认口令。
- MySQL 的 DDL 自动提交、无法整体回滚；若 `db:init` 中途失败，修复连接/权限/磁盘等问题后重启容器即可幂等重跑。

## 生产 HTTPS 与 Nginx 反代

- Compose 中的 `web` 容器在内部监听 80，宿主机映射 `${HTTP_PORT}`；生产建议在外层负载均衡或反向代理终止 TLS 后转发到 `web`，或在 `web` 前加 TLS 证书挂载；TLS 终止后浏览器使用 HTTPS，必须设置 `GF_JWT_COOKIESECURE=true`，否则刷新 Cookie 会因 `Secure` 标志缺失/不匹配导致登录态异常。
- `deploy/nginx.conf` 中 `location /api/` 通过 `resolver 127.0.0.11 valid=10s ipv6=off;` 与变量 `set $api_upstream http://server:8000;` 在请求时解析上游（Docker 内置 DNS），并用 `proxy_pass $api_upstream;` 原样转发 `/api/...`（不带尾斜杠，保留 `/api/v1/auth` 路径以匹配刷新 Cookie 的 `Path`）；`/` 与前端路由回退到 `index.html`，`index.html` 不缓存，带 hash 的静态资源缓存 7 天。这样 `server` 容器重建换 IP 后无需重启 `web` 也不会 502。
- `/api.json` 与 `/swagger` 在 Nginx 中显式返回 404，不对外暴露；生产不要额外反代这两个路径。
- `mysql` 与 `server` 端口不对宿主机暴露；若需从外网访问数据库，请使用独立安全的运维通道，不要直接发布 `3306`。
- 若改用独立域名/跨域部署前端，在后端 `GF_CORS_ALLOWORIGINS` 显式列出实际前端来源（逗号分隔）；带 Cookie 时不能使用 `*`。

## 升级与回滚

1. 升级前先备份数据库（见下节）与记录当前 Git 提交/镜像版本。
2. 拉取/切换到目标版本的代码，重新构建并启动：

   ```bash
   git pull --ff-only
   docker compose -f deploy/docker-compose.yml --env-file deploy/.env up -d --build
   docker compose -f deploy/docker-compose.yml --env-file deploy/.env logs -f server   # 确认 db:init 与接口同步成功
   ```

3. 首次启动会自动执行幂等 `db:init`（新增表/种子按版本补齐，不会清空已有数据）。
4. 回滚：切回上一个已验证的 Git 提交或镜像，再用 `up -d --build` 重建并启动。若新版本包含不兼容的表结构变更，需先恢复升级前备份；本项目的 DDL 只做幂等增量，不提供自动降级迁移。

## 备份与恢复

逻辑备份（推荐；先确保 `mysql` 容器健康）：

```bash
mkdir -p server/tmp/backups
docker compose -f deploy/docker-compose.yml --env-file deploy/.env exec -T mysql \
  sh -c 'exec mysqldump -uroot -p"$MYSQL_ROOT_PASSWORD" --single-transaction "$MYSQL_DATABASE"' \
  > server/tmp/backups/clavis-$(date +%Y%m%d%H%M%S).sql
```

恢复（会覆盖同名库内现有对象，请先停业务写入）：

```bash
docker compose -f deploy/docker-compose.yml --env-file deploy/.env exec -T mysql \
  sh -c 'exec mysql -uroot -p"$MYSQL_ROOT_PASSWORD" "$MYSQL_DATABASE"' \
  < server/tmp/backups/clavis-YYYYMMDDHHMMSS.sql
```

卷级备份/恢复需先停止 `server` 与 `mysql`（`docker compose ... stop server mysql`），再备份 Docker 卷 `mysql_data`；可用 `docker run --rm -v clavis_mysql_data:/data -v "$PWD/server/tmp/backups":/backup alpine:3.20 tar czf /backup/mysql-data.tgz -C /data .`。卷名随 Compose 项目名变化，以 `docker volume ls` 为准。Redis 仅保存 token 黑名单等临时状态，可按需备份 `redis_data` 卷，丢失只会使部分已吊销 token 记录失效。

## 许可证随产物分发

- `server` 镜像内：`/app/licenses/LICENSE`（Clavis MIT）、`/app/licenses/THIRD_PARTY_NOTICES.md`、`/app/licenses/web/LICENSE`（Vben 上游 MIT 原文）。
- `web` 镜像内：`/usr/share/nginx/html/licenses/LICENSE`、`/usr/share/nginx/html/licenses/THIRD_PARTY_NOTICES.md`、`/usr/share/nginx/html/licenses/web/LICENSE`；前端构建产物保留上游版权头。
- 分发镜像或前端静态产物时不得删除上述许可证文件；声明内容见仓库根 `THIRD_PARTY_NOTICES.md`。

## 常见问题

- **Compose 报缺少必填变量**：`deploy/.env` 未创建或缺少 `MYSQL_ROOT_PASSWORD`/`MYSQL_PASSWORD`/`GF_JWT_SECRET`；按 `deploy/.env.example` 补齐。
- **server 容器反复重启**：看 `logs server`；常见原因是 `GF_JWT_SECRET` 过短/占位值、MySQL 未健康或密码与 `MYSQL_PASSWORD` 不一致、数据库 DSN 含未转义特殊字符。
- **浏览器登录后刷新 401 循环**：检查是否在 HTTPS 页面却设置 `GF_JWT_COOKIESECURE=false`（或相反），以及前端是否经 Nginx 同源访问 `/api/`；开发环境 Vite 代理硬编码 `http://127.0.0.1:8000`，与容器栈的 8080 无关。
- **登录后接口 403**：普通用户角色需要绑定对应 API 与菜单权限；`admin` 具备全部 API/菜单，已登记 API 之外的未登记路由默认拒绝（fail-closed）。
- **宿主机端口被占用**：修改 `deploy/.env` 的 `HTTP_PORT` 后重启 `web`；本地开发端口 `8000` 被占用时可用 `GF_SERVER_ADDRESS=127.0.0.1:18000` 临时覆盖（见 [development.md](./development.md)）。
- **拉取镜像或构建依赖缓慢**：配置 Docker/构建代理或预拉取基础镜像；确认镜像版本与 `deploy/` 模板一致。
- **构建时报 `docker-image://docker.io/docker/dockerfile:1` 超时**：模板 Dockerfile 已移除未使用的 `# syntax` 指令，不再拉取外部 dockerfile frontend；若仍失败，检查基础镜像拉取与网络/代理配置。
- **server 容器重建后经 Nginx 访问接口 502**：Nginx 若使用静态 `proxy_pass http://server:8000` 会在启动时缓存旧容器 IP；本模板已通过 `resolver 127.0.0.11` 与 `$api_upstream` 变量动态解析，修改反代配置时不要改回静态上游，否则需重启 `web`。
- **容器健康检查或反向代理异常**：健康检查使用 `wget -Y off` 绕过容器环境注入的 `HTTP_PROXY`；若自定义健康检查命令，确保访问 `127.0.0.1` 时不走代理。

## 安全检查清单

- [ ] `deploy/.env` 未被提交，`GF_JWT_SECRET` 为 ≥32 字节随机值且不含占位值。
- [ ] `GF_JWT_COOKIESECURE` 与访问协议匹配（HTTPS 下为 `true`）。
- [ ] `deploy/.env` 的数据库密码为强随机值，且与 `MYSQL_PASSWORD` 一致。
- [ ] 公网只暴露 `web` 的 TLS 入口，不暴露 `server:8000`、`mysql:3306`、`redis:6379` 与 `/api.json`、`/swagger`。
- [ ] 默认管理员密码已修改；生产已按需启用 Redis 黑名单。
- [ ] 升级前已备份数据库并验证备份可读取；镜像内许可证文件随产物保留。
