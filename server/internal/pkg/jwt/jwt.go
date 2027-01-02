// Package jwt 提供 Clavis 的 access/refresh 双 token 签发、校验与 jti 黑名单。
//
// 约定（详见 docs/architecture.md 的鉴权链路）：
//   - 算法固定 HS256，密钥来自配置 jwt.secret，有效期由配置 jwt.accessExpire / jwt.refreshExpire 注入。
//   - access token 通过 Authorization: Bearer 传递；refresh token 只放 HttpOnly Cookie（clavis_refresh_token）。
//   - Claims：uid、username、roles[]、typ(access|refresh)、iss、sub、jti、iat、exp；解析时必须校验 typ、签名与过期。
//   - 登出/轮换把 token 的 jti 写入黑名单（默认本地 gcache；配置 redis.address 时用 Redis），Auth 中间件必须检查。
package jwt

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/gogf/gf/v2/util/guid"
	jwtlib "github.com/golang-jwt/jwt/v5"
)

const (
	TokenTypeAccess  = "access"
	TokenTypeRefresh = "refresh"
	issuer           = "clavis"
)

var (
	ErrInvalidToken   = errors.New("invalid token")
	ErrWrongTokenType = errors.New("wrong token type")
)

// Claims 是 access/refresh token 共用的载荷；typ 区分两类 token。
type Claims struct {
	Uid       int64    `json:"uid"`
	Username  string   `json:"username"`
	Roles     []string `json:"roles"`
	TokenType string   `json:"typ"`
	jwtlib.RegisteredClaims
}

// Manager 负责 token 的签发、解析与吊销。
type Manager struct {
	secret        []byte
	accessExpire  time.Duration
	refreshExpire time.Duration
	blacklist     Blacklist
}

// New 构建 Manager；blacklist 为 nil 时使用本地 gcache 黑名单。
func New(secret string, accessExpire, refreshExpire time.Duration, blacklist Blacklist) (*Manager, error) {
	if secret == "" {
		return nil, errors.New("jwt secret is empty")
	}
	if accessExpire <= 0 || refreshExpire <= 0 {
		return nil, errors.New("jwt expire must be positive")
	}
	if blacklist == nil {
		blacklist = NewMemoryBlacklist()
	}
	return &Manager{
		secret:        []byte(secret),
		accessExpire:  accessExpire,
		refreshExpire: refreshExpire,
		blacklist:     blacklist,
	}, nil
}

// GenerateAccessToken 签发 access token。
func (m *Manager) GenerateAccessToken(uid int64, username string, roles []string) (string, error) {
	return m.generate(uid, username, roles, TokenTypeAccess, m.accessExpire)
}

// GenerateRefreshToken 签发 refresh token。
func (m *Manager) GenerateRefreshToken(uid int64, username string, roles []string) (string, error) {
	return m.generate(uid, username, roles, TokenTypeRefresh, m.refreshExpire)
}

func (m *Manager) generate(uid int64, username string, roles []string, typ string, d time.Duration) (string, error) {
	now := time.Now()
	claims := &Claims{
		Uid:       uid,
		Username:  username,
		Roles:     roles,
		TokenType: typ,
		RegisteredClaims: jwtlib.RegisteredClaims{
			Issuer:    issuer,
			Subject:   strconv.FormatInt(uid, 10),
			ID:        guid.S(),
			IssuedAt:  jwtlib.NewNumericDate(now),
			ExpiresAt: jwtlib.NewNumericDate(now.Add(d)),
		},
	}
	return jwtlib.NewWithClaims(jwtlib.SigningMethodHS256, claims).SignedString(m.secret)
}

// RefreshExpire 返回配置的 refresh token 有效期（供下发 Cookie 的 Max-Age 使用）。
func (m *Manager) RefreshExpire() time.Duration {
	return m.refreshExpire
}

// ParseAccessToken 校验并解析 access token。
func (m *Manager) ParseAccessToken(tokenStr string) (*Claims, error) {
	return m.parse(tokenStr, TokenTypeAccess)
}

// ParseRefreshToken 校验并解析 refresh token。
func (m *Manager) ParseRefreshToken(tokenStr string) (*Claims, error) {
	return m.parse(tokenStr, TokenTypeRefresh)
}

// ConsumeRefreshToken 校验 refresh token 并原子消费其 jti（写入黑名单）；
// 仅首次消费返回 true，用于防止刷新令牌并发重放。
func (m *Manager) ConsumeRefreshToken(ctx context.Context, tokenStr string) (bool, error) {
	claims, err := m.parse(tokenStr, TokenTypeRefresh)
	if err != nil {
		return false, err
	}
	if claims.ID == "" || claims.ExpiresAt == nil {
		return false, nil
	}
	ttl := time.Until(claims.ExpiresAt.Time)
	if ttl <= 0 {
		return false, nil
	}
	return m.blacklist.Consume(ctx, claims.ID, ttl)
}

func (m *Manager) parse(tokenStr, expectedType string) (*Claims, error) {
	claims := &Claims{}
	token, err := jwtlib.ParseWithClaims(tokenStr, claims, func(t *jwtlib.Token) (interface{}, error) {
		if t.Method.Alg() != jwtlib.SigningMethodHS256.Alg() {
			return nil, fmt.Errorf("%w: unexpected signing method %s", ErrInvalidToken, t.Method.Alg())
		}
		return m.secret, nil
	},
		jwtlib.WithValidMethods([]string{jwtlib.SigningMethodHS256.Alg()}),
		jwtlib.WithExpirationRequired(),
		jwtlib.WithIssuer(issuer),
	)
	if err != nil || token == nil || !token.Valid {
		return nil, fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}
	if expectedType != "" && claims.TokenType != expectedType {
		return nil, ErrWrongTokenType
	}
	return claims, nil
}

// RevokeToken 将 token 的 jti 写入黑名单，TTL 为剩余有效期；已过期或无效 token 返回错误。
func (m *Manager) RevokeToken(ctx context.Context, tokenStr string) error {
	claims, err := m.parse(tokenStr, "")
	if err != nil {
		return err
	}
	if claims.ExpiresAt == nil {
		return nil
	}
	ttl := time.Until(claims.ExpiresAt.Time)
	if ttl <= 0 {
		return nil
	}
	return m.blacklist.Set(ctx, claims.ID, ttl)
}

// IsRevoked 查询 jti 是否已在黑名单中；jti 为空视为已失效。
func (m *Manager) IsRevoked(ctx context.Context, jti string) (bool, error) {
	if jti == "" {
		return true, nil
	}
	return m.blacklist.Has(ctx, jti)
}
