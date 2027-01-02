// 文件约定（详见 docs/extension.md 与 docs/architecture.md 的鉴权链路）：
//   - 职责：auth 控制器方法实现，仅把请求转交 service.Auth() 对应方法。
//   - 该改哪里：接口入参/出参在 server/api/auth/v1/auth.go；业务实现只在 server/internal/logic/auth/；
//     新增方法时在 v1/auth.go 定义 Req/Res 后重新运行 gf gen ctrl -m 并在此实现。
//   - 禁止事项：controller 不直接写 SQL、不拼装业务规则、不要手改 api/auth/auth.go 生成接口；
//     除 /auth/refresh 按设计直接写纯字符串外，一律返回 Res 由 Response 中间件统一包装。
//   - 相关文档：docs/extension.md、docs/architecture.md、docs/backend.md、docs/permissions.md
package auth

import (
	"context"

	"github.com/chang110/clavis/api/auth/v1"
	"github.com/chang110/clavis/internal/service"
)

func (c *ControllerV1) Login(ctx context.Context, req *v1.LoginReq) (res *v1.LoginRes, err error) {
	return service.Auth().Login(ctx, req)
}

func (c *ControllerV1) Refresh(ctx context.Context, req *v1.RefreshReq) (res *v1.RefreshRes, err error) {
	return service.Auth().Refresh(ctx, req)
}

func (c *ControllerV1) Logout(ctx context.Context, req *v1.LogoutReq) (res *v1.LogoutRes, err error) {
	return service.Auth().Logout(ctx, req)
}

func (c *ControllerV1) Codes(ctx context.Context, req *v1.CodesReq) (res *v1.CodesRes, err error) {
	return service.Auth().Codes(ctx, req)
}

func (c *ControllerV1) UserInfo(ctx context.Context, req *v1.UserInfoReq) (res *v1.UserInfoRes, err error) {
	return service.Auth().UserInfo(ctx, req)
}

func (c *ControllerV1) UpdateProfile(ctx context.Context, req *v1.UpdateProfileReq) (res *v1.UpdateProfileRes, err error) {
	return service.Auth().UpdateProfile(ctx, req)
}

func (c *ControllerV1) UpdatePassword(ctx context.Context, req *v1.UpdatePasswordReq) (res *v1.UpdatePasswordRes, err error) {
	return service.Auth().UpdatePassword(ctx, req)
}

func (c *ControllerV1) MenuAll(ctx context.Context, req *v1.MenuAllReq) (res *v1.MenuAllRes, err error) {
	return service.Auth().MenuAll(ctx, req)
}
