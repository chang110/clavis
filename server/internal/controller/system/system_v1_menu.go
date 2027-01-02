// 文件约定（详见 docs/extension.md、docs/backend.md 与 docs/permissions.md）：
//   - 职责：系统菜单管理 controller，只做参数转发到 service.Menu()。
//   - 该改哪里：接口定义改 api/system/v1/menu.go，业务逻辑改 internal/logic/menu/menu.go，
//     权限码在 seed_system.go 与 docs/permissions.md 同步；新增方法后重新执行 gf gen ctrl -m。
//   - 禁止事项：不要在 controller 写业务/SQL；不要修改生成接口 api/system/system.go。
//   - 相关文档：docs/extension.md、docs/backend.md、docs/permissions.md、docs/architecture.md
package system

import (
	"context"

	"github.com/chang110/clavis/api/system/v1"
	"github.com/chang110/clavis/internal/service"
)

// MenuList 转发菜单树查询请求。
func (c *ControllerV1) MenuList(ctx context.Context, req *v1.MenuListReq) (res *v1.MenuListRes, err error) {
	return service.Menu().List(ctx, req)
}

// MenuGet 转发菜单详情请求。
func (c *ControllerV1) MenuGet(ctx context.Context, req *v1.MenuGetReq) (res *v1.MenuGetRes, err error) {
	return service.Menu().Get(ctx, req)
}

// MenuCreate 转发创建菜单请求。
func (c *ControllerV1) MenuCreate(ctx context.Context, req *v1.MenuCreateReq) (res *v1.MenuCreateRes, err error) {
	return service.Menu().Create(ctx, req)
}

// MenuUpdate 转发更新菜单请求。
func (c *ControllerV1) MenuUpdate(ctx context.Context, req *v1.MenuUpdateReq) (res *v1.MenuUpdateRes, err error) {
	return service.Menu().Update(ctx, req)
}

// MenuDelete 转发删除菜单请求。
func (c *ControllerV1) MenuDelete(ctx context.Context, req *v1.MenuDeleteReq) (res *v1.MenuDeleteRes, err error) {
	return service.Menu().Delete(ctx, req)
}
