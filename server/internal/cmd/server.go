// 文件约定（详见 docs/architecture.md 与 docs/development.md）：
//   - 职责：加载配置、构建 JWT Manager、注册路由并阻塞运行 HTTP 服务。
//   - 启动顺序：config.Load → 解析时长 → jwt.NewBlacklist → jwt.New → g.Server() → registerRoutes → s.Run()。
//   - 禁止：不要在本文件注册具体业务路由（唯一登记处是 router.go）。
package cmd

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"

	"github.com/chang110/clavis/internal/config"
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
	s.Run()
	return nil
}
