// 文件约定（详见 docs/extension.md、docs/backend.md 与 docs/permissions.md）：
//   - 职责：系统字典管理 controller，只做参数转发到 service.Dict()。
//   - 该改哪里：接口定义改 api/system/v1/dict.go，业务逻辑改 internal/logic/dict/dict.go，
//     权限码在 seed_system.go 与 docs/permissions.md 同步；新增方法后重新执行 gf gen ctrl -m。
//   - 禁止事项：不要在 controller 写业务/SQL；不要修改生成接口 api/system/system.go。
//   - 相关文档：docs/extension.md、docs/backend.md、docs/permissions.md、docs/architecture.md
package system

import (
	"context"

	"github.com/chang110/clavis/api/system/v1"
	"github.com/chang110/clavis/internal/service"
)

// DictTypeList 转发字典类型分页列表请求。
func (c *ControllerV1) DictTypeList(ctx context.Context, req *v1.DictTypeListReq) (res *v1.DictTypeListRes, err error) {
	return service.Dict().TypeList(ctx, req)
}

// DictTypeCreate 转发创建字典类型请求。
func (c *ControllerV1) DictTypeCreate(ctx context.Context, req *v1.DictTypeCreateReq) (res *v1.DictTypeCreateRes, err error) {
	return service.Dict().TypeCreate(ctx, req)
}

// DictTypeUpdate 转发更新字典类型请求。
func (c *ControllerV1) DictTypeUpdate(ctx context.Context, req *v1.DictTypeUpdateReq) (res *v1.DictTypeUpdateRes, err error) {
	return service.Dict().TypeUpdate(ctx, req)
}

// DictTypeDelete 转发删除字典类型请求。
func (c *ControllerV1) DictTypeDelete(ctx context.Context, req *v1.DictTypeDeleteReq) (res *v1.DictTypeDeleteRes, err error) {
	return service.Dict().TypeDelete(ctx, req)
}

// DictDataList 转发字典数据分页列表请求。
func (c *ControllerV1) DictDataList(ctx context.Context, req *v1.DictDataListReq) (res *v1.DictDataListRes, err error) {
	return service.Dict().DataList(ctx, req)
}

// DictDataCreate 转发创建字典数据请求。
func (c *ControllerV1) DictDataCreate(ctx context.Context, req *v1.DictDataCreateReq) (res *v1.DictDataCreateRes, err error) {
	return service.Dict().DataCreate(ctx, req)
}

// DictDataUpdate 转发更新字典数据请求。
func (c *ControllerV1) DictDataUpdate(ctx context.Context, req *v1.DictDataUpdateReq) (res *v1.DictDataUpdateRes, err error) {
	return service.Dict().DataUpdate(ctx, req)
}

// DictDataDelete 转发删除字典数据请求。
func (c *ControllerV1) DictDataDelete(ctx context.Context, req *v1.DictDataDeleteReq) (res *v1.DictDataDeleteRes, err error) {
	return service.Dict().DataDelete(ctx, req)
}

// DictByType 转发按类型读取启用字典数据请求。
func (c *ControllerV1) DictByType(ctx context.Context, req *v1.DictByTypeReq) (res *v1.DictByTypeRes, err error) {
	return service.Dict().ByType(ctx, req)
}
