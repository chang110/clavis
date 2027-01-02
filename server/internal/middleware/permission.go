// 文件约定（详见 docs/architecture.md 的授权与 docs/extension.md）：
//   - 职责：按 (HTTP method, 路由模板) 匹配 cl_api，再按当前用户角色判定 cl_role_api。
//   - 规则：super_admin 直接放行；loginOnly 白名单（method + 完整路由模板）只要求登录；
//     未登记 cl_api 的受保护接口默认拒绝；已登记则需任一启用角色绑定，失败返回 40300。
//   - 数据访问：通过 GoFrame ORM 查询 cl_api / cl_role_api / cl_role；角色来自 Auth 中间件从 cl_user_role/cl_role(status=1) 实时加载并写入 ctx 的启用角色，不使用 access token 的 roles claims。
//   - 禁止：不要在路由处理器里重复鉴权；新增模块的 API 由启动同步/接口同步写入 cl_api。
//   - 修改白名单：只修改 loginOnlyRoutes，并与 docs/architecture.md、docs/extension.md 同步。
package middleware

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/chang110/clavis/internal/consts"
	"github.com/chang110/clavis/internal/model"
)

// loginOnlyRoutes 是登录即可访问的精确白名单：key 为 "METHOD 完整路由模板"。
var loginOnlyRoutes = map[string]struct{}{
	"GET /api/v1/auth/codes":              {},
	"GET /api/v1/user/info":               {},
	"PUT /api/v1/user/profile":            {},
	"PUT /api/v1/user/password":           {},
	"GET /api/v1/menu/all":                {},
	"GET /api/v1/system/stats":            {},
	"GET /api/v1/system/dicts/{typeCode}": {},
}

// isLoginOnly 判断 (method, 路由模板) 是否在登录即可白名单内。
func isLoginOnly(method, route string) bool {
	_, ok := loginOnlyRoutes[method+" "+route]
	return ok
}

// Permission 返回接口权限中间件。
func Permission() ghttp.HandlerFunc {
	return func(r *ghttp.Request) {
		user := model.UserFromCtx(r.Context())
		route := currentRoute(r)
		if user == nil || route == "" {
			r.Middleware.Next()
			return
		}
		ok, err := checkPermission(r.Context(), user, r.Method, route)
		if err != nil {
			g.Log().Errorf(r.Context(), "permission check failed: %+v", err)
			r.SetError(gerror.NewCode(consts.CodeInternalError, "权限校验失败"))
			return
		}
		if !ok {
			r.SetError(gerror.NewCode(consts.CodeForbidden))
			return
		}
		r.Middleware.Next()
	}
}

func checkPermission(ctx context.Context, user *model.ContextUser, method, route string) (bool, error) {
	for _, role := range user.Roles {
		if role == consts.RoleSuperAdmin {
			return true, nil
		}
	}
	if isLoginOnly(method, route) {
		return true, nil
	}
	apiId, err := g.DB().Model("cl_api").Ctx(ctx).Where("method", method).Where("path", route).Value("id")
	if err != nil {
		return false, err
	}
	if apiId.IsNil() || apiId.Int64() == 0 {
		return false, nil // 未登记 cl_api 的受保护接口默认拒绝，仅 loginOnly 白名单放行
	}
	if len(user.Roles) == 0 {
		return false, nil
	}
	count, err := g.DB().Model("cl_role_api").Ctx(ctx).
		InnerJoin("cl_role", "cl_role.id = cl_role_api.role_id").
		Where("cl_role_api.api_id", apiId.Int64()).
		Where("cl_role.status", 1).
		WhereIn("cl_role.code", user.Roles).
		Count()
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
