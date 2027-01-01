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
