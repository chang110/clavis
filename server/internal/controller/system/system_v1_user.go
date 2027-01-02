// 文件约定（详见 docs/extension.md、docs/backend.md 与 docs/permissions.md）：
//   - 职责：系统用户管理 controller，只做参数转发到 service.User()。
//   - 该改哪里：接口定义改 api/system/v1/user.go，业务逻辑改 internal/logic/user/user.go，
//     权限码在 seed_system.go 与 docs/permissions.md 同步；新增方法后重新执行 gf gen ctrl -m。
//   - 禁止事项：不要在 controller 写业务/SQL；不要修改生成接口 api/system/system.go。
//   - 相关文档：docs/extension.md、docs/backend.md、docs/permissions.md、docs/architecture.md
package system

import (
	"context"

	"github.com/chang110/clavis/api/system/v1"
	"github.com/chang110/clavis/internal/service"
)

// UserList 转发用户分页列表请求。
func (c *ControllerV1) UserList(ctx context.Context, req *v1.UserListReq) (res *v1.UserListRes, err error) {
	return service.User().List(ctx, req)
}

// UserGet 转发用户详情请求。
func (c *ControllerV1) UserGet(ctx context.Context, req *v1.UserGetReq) (res *v1.UserGetRes, err error) {
	return service.User().Get(ctx, req)
}

// UserCreate 转发创建用户请求。
func (c *ControllerV1) UserCreate(ctx context.Context, req *v1.UserCreateReq) (res *v1.UserCreateRes, err error) {
	return service.User().Create(ctx, req)
}

// UserUpdate 转发更新用户请求。
func (c *ControllerV1) UserUpdate(ctx context.Context, req *v1.UserUpdateReq) (res *v1.UserUpdateRes, err error) {
	return service.User().Update(ctx, req)
}

// UserDelete 转发删除用户请求。
func (c *ControllerV1) UserDelete(ctx context.Context, req *v1.UserDeleteReq) (res *v1.UserDeleteRes, err error) {
	return service.User().Delete(ctx, req)
}

// UserResetPassword 转发重置密码请求。
func (c *ControllerV1) UserResetPassword(ctx context.Context, req *v1.UserResetPasswordReq) (res *v1.UserResetPasswordRes, err error) {
	return service.User().ResetPassword(ctx, req)
}

// UserUpdateStatus 转发启停用请求。
func (c *ControllerV1) UserUpdateStatus(ctx context.Context, req *v1.UserUpdateStatusReq) (res *v1.UserUpdateStatusRes, err error) {
	return service.User().UpdateStatus(ctx, req)
}
