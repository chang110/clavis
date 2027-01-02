// Package config 负责加载并校验 Clavis 后端配置。
//
// 约定（详见 docs/configuration.md）：
//   - 配置项唯一来源是 server/manifest/config/config.yaml；新增/删除配置项时同步 docs/configuration.md 与 server/.env.example。
//   - 本包只做配置读取与类型化；业务代码通过 Load 读取后注入（或从依赖中获得），不要把 g.Cfg().MustGet 散落在业务逻辑里。
//   - 环境变量覆盖沿用 GoFrame 的 GF_ 前缀机制；ApplyEnvOverrides 显式应用 .env 与 GF_ 变量，不另造前缀。
package config

import (
	"context"
	"strings"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

// Config 是后端运行所需的配置聚合。
type Config struct {
	JWT   JWT
	CORS  CORS
	App   App
	Redis Redis
}

// JWT 是 JWT 与 refresh Cookie 配置。
type JWT struct {
	Secret        string
	AccessExpire  string
	RefreshExpire string
	CookieName    string
	CookieSecure  bool
}

// CORS 是跨域配置。
type CORS struct {
	AllowOrigins string
}

// App 是应用行为配置。
type App struct {
	SyncApiOnStart bool
}

// Redis 是可选 Redis 配置（address 为空时使用本地 gcache）。
type Redis struct {
	Address string
}

const (
	// minJWTSecretBytes 是 HS256 签名密钥的最小长度（256 位）。
	minJWTSecretBytes = 32
	// placeholderJWTSecret 是历史文档/示例中出现过的公开占位密钥，必须拒绝启动。
	placeholderJWTSecret = "change-me-in-production"
)

// Load 从 GoFrame 配置（manifest/config/config.yaml + 环境变量覆盖）读取并校验配置。
func Load(ctx context.Context) (*Config, error) {
	if err := ApplyEnvOverrides(ctx); err != nil {
		return nil, err
	}
	cfg := &Config{
		JWT: JWT{
			Secret:        g.Cfg().MustGet(ctx, "jwt.secret").String(),
			AccessExpire:  g.Cfg().MustGet(ctx, "jwt.accessExpire").String(),
			RefreshExpire: g.Cfg().MustGet(ctx, "jwt.refreshExpire").String(),
			CookieName:    g.Cfg().MustGet(ctx, "jwt.cookieName").String(),
			CookieSecure:  g.Cfg().MustGet(ctx, "jwt.cookieSecure").Bool(),
		},
		CORS: CORS{
			AllowOrigins: g.Cfg().MustGet(ctx, "cors.allowOrigins").String(),
		},
		App: App{
			SyncApiOnStart: g.Cfg().MustGet(ctx, "app.syncApiOnStart").Bool(),
		},
		Redis: Redis{
			Address: g.Cfg().MustGet(ctx, "redis.address").String(),
		},
	}
	if err := validateJWTSecret(cfg.JWT.Secret); err != nil {
		return nil, err
	}
	if cfg.JWT.CookieName == "" {
		return nil, gerror.New("配置 jwt.cookieName 不能为空")
	}
	if _, err := cfg.JWT.AccessExpireDuration(); err != nil {
		return nil, err
	}
	if _, err := cfg.JWT.RefreshExpireDuration(); err != nil {
		return nil, err
	}
	return cfg, nil
}

// validateJWTSecret 拒绝空值、公开占位值与长度不足的 JWT 密钥，避免以弱密钥启动。
func validateJWTSecret(secret string) error {
	trimmed := strings.TrimSpace(secret)
	if trimmed == "" {
		return gerror.New("配置 jwt.secret 不能为空（至少 32 字节随机密钥，可用 GF_JWT_SECRET 注入）")
	}
	if trimmed == placeholderJWTSecret {
		return gerror.New("配置 jwt.secret 不能使用公开占位值，请通过 GF_JWT_SECRET 提供至少 32 字节随机密钥")
	}
	if len(trimmed) < minJWTSecretBytes {
		return gerror.Newf("配置 jwt.secret 长度不足：至少 %d 字节（可用 openssl rand -hex 32 生成）", minJWTSecretBytes)
	}
	return nil
}

// AccessExpireDuration 解析 access token 有效期。
func (j JWT) AccessExpireDuration() (time.Duration, error) {
	return parseDuration("jwt.accessExpire", j.AccessExpire)
}

// RefreshExpireDuration 解析 refresh token 有效期。
func (j JWT) RefreshExpireDuration() (time.Duration, error) {
	return parseDuration("jwt.refreshExpire", j.RefreshExpire)
}

func parseDuration(key, value string) (time.Duration, error) {
	d, err := time.ParseDuration(value)
	if err != nil || d <= 0 {
		return 0, gerror.Newf("配置 %s 无效: %q（需为 time.ParseDuration 可解析的正时长，如 30m、168h）", key, value)
	}
	return d, nil
}
