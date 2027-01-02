// 文件约定（详见 docs/architecture.md 的鉴权链路与 docs/extension.md）：
//   - 职责：解析 Authorization: Bearer <access token>，校验签名/过期/类型/黑名单后实时校验用户状态与启用角色，并把当前用户写入请求上下文。
//   - 白名单：免登录路由只在下方 publicRoutes 维护（完整路由模板，含 /api/v1 前缀）；新增公开接口改这里并同步文档。
//   - 禁止：不要在本文件写业务逻辑；权限校验属于 permission.go；授权判定不得直接使用 access token 中可能过期的状态与角色 claims。
package middleware

import (
	"net/http"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/chang110/clavis/internal/consts"
	"github.com/chang110/clavis/internal/model"
	"github.com/chang110/clavis/internal/pkg/jwt"
)

// publicRoute 是免登录路由的匹配键：HTTP 方法 + 完整路由模板（含 /api/v1 前缀）。
type publicRoute struct {
	method string
	path   string
}

// publicRoutes 是免登录路由（按 HTTP 方法 + 完整路由模板匹配，与 /api/v1 分组前缀一致）。
// 新增公开接口时只改这里，并同步 docs/architecture.md 的鉴权链路说明。
var publicRoutes = map[publicRoute]struct{}{
	{method: http.MethodPost, path: "/api/v1/auth/login"}:   {},
	{method: http.MethodPost, path: "/api/v1/auth/refresh"}: {},
	// 登出不依赖有效 access token：凭 refresh Cookie 也能撤销会话并清除 Cookie。
	{method: http.MethodPost, path: "/api/v1/auth/logout"}: {},
}

// currentRoute 返回当前请求命中处理器注册的路由模板（如 /api/v1/system/users/{id}）；
// 未命中路由（如 404）时返回空字符串。
func currentRoute(r *ghttp.Request) string {
	serve := r.GetServeHandler()
	if serve == nil || serve.Handler == nil || serve.Handler.Router == nil {
		return ""
	}
	return serve.Handler.Router.Uri
}

// Auth 返回认证中间件：解析 Authorization: Bearer <access token>，校验黑名单并实时查询用户状态与启用角色后写入 ctx。
// 免登录路由见 publicRoutes；未认证统一返回 40100（HTTP 401），由 Response 中间件包装。
func Auth(tokens *jwt.Manager) ghttp.HandlerFunc {
	return func(r *ghttp.Request) {
		if _, ok := publicRoutes[publicRoute{method: r.Method, path: currentRoute(r)}]; ok {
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
		ctx := r.Context()
		record, err := g.DB().Model("cl_user").Ctx(ctx).
			Fields("username,status").Where("id", claims.Uid).WhereNull("deleted_at").One()
		if err != nil {
			g.Log().Errorf(ctx, "load current user failed: %+v", err)
			r.SetError(gerror.NewCode(consts.CodeInternalError, "认证服务异常"))
			return
		}
		if record.IsEmpty() || record["status"].Int() != 1 {
			r.SetError(gerror.NewCode(consts.CodeUnauthorized, "账号已被禁用或不存在，请重新登录"))
			return
		}
		roleRows, err := g.DB().Model("cl_user_role ur").Ctx(ctx).
			InnerJoin("cl_role r", "r.id = ur.role_id").
			Fields("r.code").
			Where("ur.user_id", claims.Uid).
			Where("r.status", 1).
			Order("r.sort ASC, r.id ASC").
			All()
		if err != nil {
			g.Log().Errorf(ctx, "load current user roles failed: %+v", err)
			r.SetError(gerror.NewCode(consts.CodeInternalError, "认证服务异常"))
			return
		}
		roles := make([]string, 0, len(roleRows))
		for _, row := range roleRows {
			roles = append(roles, row["code"].String())
		}
		user := &model.ContextUser{
			Uid:      claims.Uid,
			Username: record["username"].String(),
			Roles:    roles,
		}
		r.SetCtx(model.WithUser(ctx, user))
		r.Middleware.Next()
	}
}
