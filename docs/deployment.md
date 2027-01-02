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

1. 设置 `jwt.secret`（环境变量 `GF_JWT_SECRET`）为至少 32 字节随机密钥，禁止空值或占位值（否则拒绝启动）；设置 `jwt.cookieSecure: true`
2. `database.default.debug` 置 `false`；`logger.level` 按需调整
3. 关闭或限制 `/swagger`、`/api.json` 访问
4. `cors.allowOrigins` 显式列出实际前端域名（跨域携带 refresh token Cookie 必须使用显式来源，不能用 `*`）
5. Nginx 将 `/api` 反代到后端 `:8000`，其余路径回退到前端 `index.html`
6. 首次部署执行 `db:init`（幂等），并修改默认管理员密码
7. 保留 `web/LICENSE` 等许可证文件随产物分发
