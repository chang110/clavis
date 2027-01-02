// Package cmd 提供进程入口与 HTTP 服务装配。
//
// 约定（详见 docs/extension.md 与 docs/architecture.md）：
//   - 本文件是全站唯一的路由与中间件注册处；新增模块在此 group.Bind(...) 追加一行，已有模块加接口不改这里。
//   - CORS → RequestLog → Response 全局挂载（未匹配路由也走统一响应）；Auth → Permission 只挂在 /api/v1 分组已匹配路由上。
//   - 免登录白名单维护在 internal/middleware/auth.go；固定完整顺序为 CORS → RequestLog → Response → Auth → Permission。
//   - 修改 /api/v1 前缀需同步：cl_api.path 数据、前端 VITE_GLOB_API_URL、refresh Cookie Path（/api/v1/auth）。
//   - 启动同步通过 apiSyncPlugin 在 GoFrame preBind 路由注册完成后、开始监听前执行；禁止在 registerRoutes 之前直接扫描路由。
package cmd

import (
	"context"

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
	// 插件在 Server.Start 完成 preBind 路由注册后、监听端口前安装：此时 GetRoutes 才能看到全部业务路由。
	s.Plugin(&apiSyncPlugin{cfg: cfg})
}

// apiSyncPlugin 把启动接口同步挂到 GoFrame 生命周期中，确保路由已真正绑定；
// 同步失败会返回错误并阻止服务启动。
type apiSyncPlugin struct {
	cfg *config.Config
}

func (p *apiSyncPlugin) Name() string { return "clavis-api-sync" }

func (p *apiSyncPlugin) Author() string { return "clavis" }

func (p *apiSyncPlugin) Version() string { return "1.0.0" }

func (p *apiSyncPlugin) Description() string { return "启动时同步业务路由到接口权限表" }

func (p *apiSyncPlugin) Install(s *ghttp.Server) error {
	return syncAPIsOnStart(context.Background(), s, p.cfg)
}

func (p *apiSyncPlugin) Remove() error { return nil }
