// 文件约定（详见 docs/architecture.md 与 docs/development.md）：
//   - 职责：加载配置、构建 JWT Manager、注册路由、按配置同步接口数据并阻塞运行 HTTP 服务。
//   - 启动顺序：config.Load → 解析时长 → jwt.NewBlacklist → jwt.New → g.Server() → registerRoutes → syncAPIsOnStart → s.Run()。
//   - 该改哪里：仅启动编排改本文件；具体业务路由只在 router.go 登记；接口同步实现位于 internal/logic/api。
//   - 禁止事项：不要在本文件注册具体业务路由；不要吞掉启动同步失败（失败必须阻止启动）。
package cmd

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/chang110/clavis/internal/config"
	apilogic "github.com/chang110/clavis/internal/logic/api"
	"github.com/chang110/clavis/internal/pkg/jwt"
)

// runServer 加载配置、构建 token 管理器、注册路由并启动 HTTP 服务（阻塞）。
func runServer(ctx context.Context) error {
	cfg, err := config.Load(ctx)
	if err != nil {
		return err
	}
	accessExpire, err := cfg.JWT.AccessExpireDuration()
	if err != nil {
		return err
	}
	refreshExpire, err := cfg.JWT.RefreshExpireDuration()
	if err != nil {
		return err
	}
	blacklist, err := jwt.NewBlacklist(cfg.Redis.Address)
	if err != nil {
		return err
	}
	tokens, err := jwt.New(cfg.JWT.Secret, accessExpire, refreshExpire, blacklist)
	if err != nil {
		return err
	}
	s := g.Server()
	registerRoutes(s, cfg, tokens)
	if err := syncAPIsOnStart(ctx, s, cfg); err != nil {
		return err
	}
	s.Run()
	return nil
}

// syncAPIsOnStart 在启动时按 app.syncApiOnStart 决定是否同步已注册路由到 cl_api，并补齐默认角色绑定。
func syncAPIsOnStart(ctx context.Context, s *ghttp.Server, cfg *config.Config) error {
	if !cfg.App.SyncApiOnStart {
		return nil
	}
	added, err := apilogic.SyncWithServer(ctx, s)
	if err != nil {
		return fmt.Errorf("启动同步接口数据失败: %w", err)
	}
	g.Log().Infof(ctx, "接口同步完成，新增 %d 条路由", added)
	return nil
}
