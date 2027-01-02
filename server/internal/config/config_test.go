package config

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"
)

const testConfig = `
jwt:
  secret: "0123456789abcdef0123456789abcdef"
  accessExpire: "30m"
  refreshExpire: "168h"
  cookieName: "clavis_refresh_token"
  cookieSecure: false
redis:
  address: ""
cors:
  allowOrigins: "http://localhost:5777,http://127.0.0.1:5777"
app:
  syncApiOnStart: true
`

func setConfigContent(t *testing.T, content string) {
	t.Helper()
	adapter, ok := g.Cfg().GetAdapter().(*gcfg.AdapterFile)
	if !ok {
		t.Fatalf("unexpected config adapter type %T", g.Cfg().GetAdapter())
	}
	// 注：GoFrame v2.10 的 AdapterFile.SetContent 不返回 error；按语句调用可兼容不同版本签名。
	adapter.SetContent(content)
}

func TestLoad(t *testing.T) {
	setConfigContent(t, testConfig)
	cfg, err := Load(context.Background())
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.JWT.Secret != "0123456789abcdef0123456789abcdef" || cfg.JWT.CookieName != "clavis_refresh_token" {
		t.Fatalf("unexpected jwt config: %+v", cfg.JWT)
	}
	if cfg.CORS.AllowOrigins != "http://localhost:5777,http://127.0.0.1:5777" || !cfg.App.SyncApiOnStart {
		t.Fatalf("unexpected cors/app config: %+v %+v", cfg.CORS, cfg.App)
	}
	access, err := cfg.JWT.AccessExpireDuration()
	if err != nil || access != 30*time.Minute {
		t.Fatalf("access expire = %v, err = %v", access, err)
	}
	refresh, err := cfg.JWT.RefreshExpireDuration()
	if err != nil || refresh != 168*time.Hour {
		t.Fatalf("refresh expire = %v, err = %v", refresh, err)
	}
}

func TestLoadAppliesEnvOverrides(t *testing.T) {
	setConfigContent(t, testConfig)
	t.Setenv("GF_JWT_SECRET", "fedcba9876543210fedcba9876543210")
	t.Setenv("GF_REDIS_ADDRESS", "127.0.0.1:6379")
	t.Setenv("GF_APP_SYNCAPIONSTART", "false")
	t.Setenv("GF_CORS_ALLOWORIGINS", "https://env.example")
	cfg, err := Load(context.Background())
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.JWT.Secret != "fedcba9876543210fedcba9876543210" || cfg.Redis.Address != "127.0.0.1:6379" || cfg.App.SyncApiOnStart || cfg.CORS.AllowOrigins != "https://env.example" {
		t.Fatalf("env overrides not applied: %+v", cfg)
	}
}

func TestLoadRejectsInvalidDuration(t *testing.T) {
	setConfigContent(t, strings.Replace(testConfig, `"30m"`, `"bad"`, 1))
	if _, err := Load(context.Background()); err == nil {
		t.Fatal("Load() want error for invalid duration, got nil")
	}
}

func TestLoadRejectsEmptySecret(t *testing.T) {
	setConfigContent(t, strings.Replace(testConfig, `"0123456789abcdef0123456789abcdef"`, `""`, 1))
	if _, err := Load(context.Background()); err == nil {
		t.Fatal("Load() want error for empty secret, got nil")
	}
}

func TestLoadRejectsPlaceholderSecret(t *testing.T) {
	setConfigContent(t, strings.Replace(testConfig, `"0123456789abcdef0123456789abcdef"`, `"change-me-in-production"`, 1))
	if _, err := Load(context.Background()); err == nil || !strings.Contains(err.Error(), "jwt.secret") {
		t.Fatalf("Load() error = %v, want jwt.secret placeholder rejection", err)
	}
}

func TestLoadRejectsShortSecret(t *testing.T) {
	setConfigContent(t, strings.Replace(testConfig, `"0123456789abcdef0123456789abcdef"`, `"short-secret"`, 1))
	if _, err := Load(context.Background()); err == nil || !strings.Contains(err.Error(), "jwt.secret") {
		t.Fatalf("Load() error = %v, want jwt.secret minimum length rejection", err)
	}
}
