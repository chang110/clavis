// 文件约定（详见 docs/extension.md、docs/backend.md 与 docs/permissions.md）：
//   - 职责：系统接口管理 controller，只做参数转发到 service.Api()。
//   - 该改哪里：接口定义改 api/system/v1/api.go，业务逻辑改 internal/logic/api/api.go，
//     权限码在 seed_system.go 与 docs/permissions.md 同步；新增方法后重新执行 gf gen ctrl -m。
//   - 禁止事项：不要在 controller 写业务/SQL；不要修改生成接口 api/system/system.go。
//   - 相关文档：docs/extension.md、docs/backend.md、docs/permissions.md、docs/architecture.md
package system

import (
	"context"

	"github.com/chang110/clavis/api/system/v1"
	"github.com/chang110/clavis/internal/service"
)

// ApiList 转发接口分页列表请求。
func (c *ControllerV1) ApiList(ctx context.Context, req *v1.ApiListReq) (res *v1.ApiListRes, err error) {
	return service.Api().List(ctx, req)
}

// ApiCreate 转发创建接口请求。
func (c *ControllerV1) ApiCreate(ctx context.Context, req *v1.ApiCreateReq) (res *v1.ApiCreateRes, err error) {
	return service.Api().Create(ctx, req)
}

// ApiUpdate 转发更新接口请求。
func (c *ControllerV1) ApiUpdate(ctx context.Context, req *v1.ApiUpdateReq) (res *v1.ApiUpdateRes, err error) {
	return service.Api().Update(ctx, req)
}

// ApiDelete 转发删除接口请求。
func (c *ControllerV1) ApiDelete(ctx context.Context, req *v1.ApiDeleteReq) (res *v1.ApiDeleteRes, err error) {
	return service.Api().Delete(ctx, req)
}

// ApiSync 转发路由同步请求。
func (c *ControllerV1) ApiSync(ctx context.Context, req *v1.ApiSyncReq) (res *v1.ApiSyncRes, err error) {
	return service.Api().Sync(ctx, req)
}
