// 文件约定（详见 docs/extension.md、docs/backend.md 与 docs/permissions.md）：
//   - 职责：系统角色管理 controller，只做参数转发到 service.Role()。
//   - 该改哪里：接口定义改 api/system/v1/role.go，业务逻辑改 internal/logic/role/role.go，
//     权限码在 seed_system.go 与 docs/permissions.md 同步；新增方法后重新执行 gf gen ctrl -m。
//   - 禁止事项：不要在 controller 写业务/SQL；不要修改生成接口 api/system/system.go。
//   - 相关文档：docs/extension.md、docs/backend.md、docs/permissions.md、docs/architecture.md
package system

import (
	"context"

	"github.com/chang110/clavis/api/system/v1"
	"github.com/chang110/clavis/internal/service"
)

// RoleList 转发角色分页列表请求。
func (c *ControllerV1) RoleList(ctx context.Context, req *v1.RoleListReq) (res *v1.RoleListRes, err error) {
	return service.Role().List(ctx, req)
}

// RoleGet 转发角色详情请求。
func (c *ControllerV1) RoleGet(ctx context.Context, req *v1.RoleGetReq) (res *v1.RoleGetRes, err error) {
	return service.Role().Get(ctx, req)
}

// RoleCreate 转发创建角色请求。
func (c *ControllerV1) RoleCreate(ctx context.Context, req *v1.RoleCreateReq) (res *v1.RoleCreateRes, err error) {
	return service.Role().Create(ctx, req)
}

// RoleUpdate 转发更新角色请求。
func (c *ControllerV1) RoleUpdate(ctx context.Context, req *v1.RoleUpdateReq) (res *v1.RoleUpdateRes, err error) {
	return service.Role().Update(ctx, req)
}

// RoleDelete 转发删除角色请求。
func (c *ControllerV1) RoleDelete(ctx context.Context, req *v1.RoleDeleteReq) (res *v1.RoleDeleteRes, err error) {
	return service.Role().Delete(ctx, req)
}

// RoleMenus 转发角色菜单绑定查询请求。
func (c *ControllerV1) RoleMenus(ctx context.Context, req *v1.RoleMenusReq) (res *v1.RoleMenusRes, err error) {
	return service.Role().GetMenus(ctx, req)
}

// RoleUpdateMenus 转发角色菜单绑定更新请求。
func (c *ControllerV1) RoleUpdateMenus(ctx context.Context, req *v1.RoleUpdateMenusReq) (res *v1.RoleUpdateMenusRes, err error) {
	return service.Role().UpdateMenus(ctx, req)
}

// RoleApis 转发角色 API 绑定查询请求。
func (c *ControllerV1) RoleApis(ctx context.Context, req *v1.RoleApisReq) (res *v1.RoleApisRes, err error) {
	return service.Role().GetApis(ctx, req)
}

// RoleUpdateApis 转发角色 API 绑定更新请求。
func (c *ControllerV1) RoleUpdateApis(ctx context.Context, req *v1.RoleUpdateApisReq) (res *v1.RoleUpdateApisRes, err error) {
	return service.Role().UpdateApis(ctx, req)
}
