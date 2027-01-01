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
