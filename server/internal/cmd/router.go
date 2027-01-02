// Package cmd 提供进程入口与 HTTP 服务装配。
//
// 约定（详见 docs/extension.md 与 docs/architecture.md）：
//   - 本文件是全站唯一的路由与中间件注册处；新增模块在此 group.Bind(...) 追加一行，已有模块加接口不改这里。
//   - CORS → RequestLog → Response 全局挂载（未匹配路由也走统一响应）；Auth → Permission 只挂在 /api/v1 分组已匹配路由上。
//   - 免登录白名单维护在 internal/middleware/auth.go；固定完整顺序为 CORS → RequestLog → Response → Auth → Permission。
//   - 修改 /api/v1 前缀需同步：cl_api.path 数据、前端 VITE_GLOB_API_URL、refresh Cookie Path（/api/v1/auth）。
//   - 当前已接入 auth、system（用户、角色、菜单、API、字典、统计）、example（示例文章）模块；后续模块按计划继续在本文件追加绑定。
package cmd

import (
	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/chang110/clavis/internal/config"
	authctl "github.com/chang110/clavis/internal/controller/auth"
	examplectl "github.com/chang110/clavis/internal/controller/example"
	systemctl "github.com/chang110/clavis/internal/controller/system"
	_ "github.com/chang110/clavis/internal/logic"
	authlogic "github.com/chang110/clavis/internal/logic/auth"
	"github.com/chang110/clavis/internal/middleware"
	"github.com/chang110/clavis/internal/pkg/jwt"
)

// registerRoutes 把全局中间件、/api/v1 分组及分组中间件注册到 server 上。
func registerRoutes(s *ghttp.Server, cfg *config.Config, tokens *jwt.Manager) {
	registerRoutesWith(s, cfg, tokens, nil)
}

// registerRoutesWith 是 registerRoutes 的装配实现；bind 仅用于测试向生产分组挂载探针路由，运行时传 nil。
func registerRoutesWith(s *ghttp.Server, cfg *config.Config, tokens *jwt.Manager, bind func(*ghttp.RouterGroup)) {
	// 基础三件套必须是全局中间件：分组中间件只在路由命中时执行，无法覆盖 404/405 等框架响应。
	s.Use(
		middleware.CORS(cfg.CORS.AllowOrigins),
		middleware.RequestLog(),
		middleware.Response(),
	)
	// 认证逻辑的令牌/Cookie 配置与路由装配同源，测试与生产都经过这里。
	authlogic.Configure(tokens, cfg.JWT)
	s.Group("/api/v1", func(group *ghttp.RouterGroup) {
		group.Middleware(
			middleware.Auth(tokens),
			middleware.Permission(),
		)
		group.Bind(authctl.NewV1(), systemctl.NewV1(), examplectl.NewV1())
		if bind != nil {
			bind(group)
		}
	})
}
