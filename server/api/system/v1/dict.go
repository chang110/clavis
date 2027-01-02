// 文件约定（详见 docs/extension.md、docs/backend.md 与 docs/permissions.md）：
//   - 职责：系统字典管理 API 的入参/出参定义（字典类型与字典数据的查询、创建、更新、删除，以及按类型读取启用数据）。
//   - 该改哪里：字段/校验/路径变更只改本文件，并同步 docs/extension.md 与前端 API 类型；
//     权限码变化同步 docs/permissions.md 与 seed_system.go；业务实现在 internal/logic/dict/dict.go，
//     controller 在 internal/controller/system/system_v1_dict.go。
//   - 禁止事项：g.Meta 的 path 必须写完整相对路径（/system/dict-types、/system/dict-data、/system/dicts/{typeCode}，
//     Bind 不会按包名推导前缀）；入参必须带 v: 校验且使用中文提示；字典状态只能为 0 或 1；
//     /system/dicts/{typeCode} 为登录即可接口，不要在 DTO 暴露内部表结构。
//   - 相关文档：docs/extension.md、docs/backend.md、docs/permissions.md、docs/database.md
package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/chang110/clavis/internal/model"
)

// DictTypeListReq 是 GET /api/v1/system/dict-types 的请求。
type DictTypeListReq struct {
	g.Meta   `path:"/system/dict-types" method:"get" tags:"SystemDict" summary:"字典类型列表"`
	Page     int    `json:"page" in:"query" dc:"页码"`
	PageSize int    `json:"pageSize" in:"query" dc:"每页数量"`
	Keyword  string `json:"keyword" in:"query" dc:"编码/名称关键字"`
	Status   *int   `json:"status" in:"query" dc:"状态 0禁用 1启用"`
}

// DictTypeListRes 是字典类型分页列表响应。
type DictTypeListRes = model.DictTypeListResult

// DictTypeCreateReq 是 POST /api/v1/system/dict-types 的请求。
type DictTypeCreateReq struct {
	g.Meta `path:"/system/dict-types" method:"post" tags:"SystemDict" summary:"创建字典类型"`
	Code   string `json:"code" v:"required#请输入字典类型编码" dc:"类型编码"`
	Name   string `json:"name" v:"required#请输入字典类型名称" dc:"类型名称"`
	Status *int   `json:"status" dc:"状态 0禁用 1启用，缺省为 1"`
	Remark string `json:"remark" dc:"备注"`
}

// DictTypeCreateRes 是创建字典类型响应。
type DictTypeCreateRes = model.DictTypeItem

// DictTypeUpdateReq 是 PUT /api/v1/system/dict-types/{id} 的请求。
type DictTypeUpdateReq struct {
	g.Meta `path:"/system/dict-types/{id}" method:"put" tags:"SystemDict" summary:"更新字典类型"`
	Id     int64  `json:"id" in:"path" v:"required#字典类型ID不能为空" dc:"字典类型 ID"`
	Code   string `json:"code" v:"required#请输入字典类型编码" dc:"类型编码，变更时级联数据"`
	Name   string `json:"name" v:"required#请输入字典类型名称" dc:"类型名称"`
	Status *int   `json:"status" v:"required#请选择状态" dc:"状态 0禁用 1启用，必填"`
	Remark string `json:"remark" dc:"备注"`
}

// DictTypeUpdateRes 是更新字典类型响应。
type DictTypeUpdateRes = model.DictTypeItem

// DictTypeDeleteReq 是 DELETE /api/v1/system/dict-types/{id} 的请求。
type DictTypeDeleteReq struct {
	g.Meta `path:"/system/dict-types/{id}" method:"delete" tags:"SystemDict" summary:"删除字典类型"`
	Id     int64 `json:"id" in:"path" v:"required#字典类型ID不能为空" dc:"字典类型 ID"`
}

// DictTypeDeleteRes 是删除字典类型响应（{}），删除类型时级联删除其字典数据。
type DictTypeDeleteRes = model.Empty

// DictDataListReq 是 GET /api/v1/system/dict-data 的请求。
type DictDataListReq struct {
	g.Meta   `path:"/system/dict-data" method:"get" tags:"SystemDict" summary:"字典数据列表"`
	Page     int    `json:"page" in:"query" dc:"页码"`
	PageSize int    `json:"pageSize" in:"query" dc:"每页数量"`
	TypeCode string `json:"typeCode" in:"query" dc:"字典类型编码"`
	Keyword  string `json:"keyword" in:"query" dc:"标签/键值关键字"`
	Status   *int   `json:"status" in:"query" dc:"状态 0禁用 1启用"`
}

// DictDataListRes 是字典数据分页列表响应。
type DictDataListRes = model.DictDataListResult

// DictDataCreateReq 是 POST /api/v1/system/dict-data 的请求。
type DictDataCreateReq struct {
	g.Meta   `path:"/system/dict-data" method:"post" tags:"SystemDict" summary:"创建字典数据"`
	TypeCode string `json:"typeCode" v:"required#请输入字典类型编码" dc:"字典类型编码"`
	Label    string `json:"label" v:"required#请输入字典标签" dc:"字典标签"`
	Value    string `json:"value" v:"required#请输入字典键值" dc:"字典键值"`
	Sort     int    `json:"sort" dc:"排序值，升序"`
	Status   *int   `json:"status" dc:"状态 0禁用 1启用，缺省为 1"`
	Remark   string `json:"remark" dc:"备注"`
}

// DictDataCreateRes 是创建字典数据响应。
type DictDataCreateRes = model.DictDataItem

// DictDataUpdateReq 是 PUT /api/v1/system/dict-data/{id} 的请求。
type DictDataUpdateReq struct {
	g.Meta   `path:"/system/dict-data/{id}" method:"put" tags:"SystemDict" summary:"更新字典数据"`
	Id       int64  `json:"id" in:"path" v:"required#字典数据ID不能为空" dc:"字典数据 ID"`
	TypeCode string `json:"typeCode" v:"required#请输入字典类型编码" dc:"字典类型编码"`
	Label    string `json:"label" v:"required#请输入字典标签" dc:"字典标签"`
	Value    string `json:"value" v:"required#请输入字典键值" dc:"字典键值"`
	Sort     int    `json:"sort" dc:"排序值，升序"`
	Status   *int   `json:"status" v:"required#请选择状态" dc:"状态 0禁用 1启用，必填"`
	Remark   string `json:"remark" dc:"备注"`
}

// DictDataUpdateRes 是更新字典数据响应。
type DictDataUpdateRes = model.DictDataItem

// DictDataDeleteReq 是 DELETE /api/v1/system/dict-data/{id} 的请求。
type DictDataDeleteReq struct {
	g.Meta `path:"/system/dict-data/{id}" method:"delete" tags:"SystemDict" summary:"删除字典数据"`
	Id     int64 `json:"id" in:"path" v:"required#字典数据ID不能为空" dc:"字典数据 ID"`
}

// DictDataDeleteRes 是删除字典数据响应（{}）。
type DictDataDeleteRes = model.Empty

// DictByTypeReq 是 GET /api/v1/system/dicts/{typeCode} 的请求（登录即可，不校验按钮权限码）。
type DictByTypeReq struct {
	g.Meta   `path:"/system/dicts/{typeCode}" method:"get" tags:"SystemDict" summary:"按类型读取启用字典数据"`
	TypeCode string `json:"typeCode" in:"path" v:"required#字典类型编码不能为空" dc:"字典类型编码"`
}

// DictByTypeRes 是启用字典数据列表响应。
type DictByTypeRes []*model.DictDataItem
