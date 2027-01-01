// 文件约定（详见 docs/architecture.md 的鉴权链路与 docs/extension.md）：
//   - 职责：解析 Authorization: Bearer <access token>，校验签名/过期/类型/黑名单后把当前用户写入请求上下文。
//   - 白名单：免登录路由只在下方 publicRoutes 维护（完整路由模板，含 /api/v1 前缀）；新增公开接口改这里并同步文档。
//   - 禁止：不要在本文件写业务逻辑；权限校验属于 permission.go。
package middleware

import (
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/chang110/clavis/internal/consts"
	"github.com/chang110/clavis/internal/model"
	"github.com/chang110/clavis/internal/pkg/jwt"
)

// publicRoutes 是免登录路由（按完整路由模板匹配，与 /api/v1 分组前缀一致）。
// 新增公开接口时只改这里，并同步 docs/architecture.md 的鉴权链路说明。
var publicRoutes = map[string]struct{}{
	"/api/v1/auth/login":   {},
	"/api/v1/auth/refresh": {},
}

// Auth 返回认证中间件：解析 Authorization: Bearer <access token>，校验后把当前用户写入 ctx。
// 免登录路由见 publicRoutes；未认证统一返回 40100（HTTP 401），由 Response 中间件包装。
func Auth(tokens *jwt.Manager) ghttp.HandlerFunc {
	return func(r *ghttp.Request) {
		if _, ok := publicRoutes[r.URL.Path]; ok {
			r.Middleware.Next()
			return
		}
		header := r.Header.Get("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			r.SetError(gerror.NewCode(consts.CodeUnauthorized, "请先登录"))
			return
		}
		tokenStr := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
		if tokenStr == "" {
			r.SetError(gerror.NewCode(consts.CodeUnauthorized, "请先登录"))
			return
		}
		claims, err := tokens.ParseAccessToken(tokenStr)
		if err != nil {
			r.SetError(gerror.NewCode(consts.CodeUnauthorized, "登录已过期或令牌无效"))
			return
		}
		revoked, err := tokens.IsRevoked(r.Context(), claims.ID)
		if err != nil || revoked {
			r.SetError(gerror.NewCode(consts.CodeUnauthorized, "登录已失效，请重新登录"))
			return
		}
		user := &model.ContextUser{
			Uid:      claims.Uid,
			Username: claims.Username,
			Roles:    claims.Roles,
		}
		r.SetCtx(model.WithUser(r.Context(), user))
		r.Middleware.Next()
	}
}
