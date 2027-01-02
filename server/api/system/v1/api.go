// 文件约定（详见 docs/extension.md、docs/backend.md 与 docs/permissions.md）：
//   - 职责：系统接口管理 API 的入参/出参定义（分页列表、创建、更新、删除、路由同步）。
//   - 该改哪里：字段/校验/路径变更只改本文件，并同步 docs/extension.md、前端 API 类型；
//     权限码变化同步 docs/permissions.md 与 seed_system.go；新增方法在 logic/api 与 controller/system 实现。
//   - 禁止事项：g.Meta 的 path 必须写完整相对路径（含 /system/apis 前缀，Bind 不会按包名推导前缀）；
//     入参必须带 v: 校验且使用中文提示；method 仅允许 GET/POST/PUT/DELETE/PATCH，path 必须以 /api/v1/ 开头；不要暴露内部表结构。
//   - 相关文档：docs/extension.md、docs/backend.md、docs/permissions.md、docs/database.md
package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/chang110/clavis/internal/model"
)

// ApiListReq 是 GET /api/v1/system/apis 的请求。
type ApiListReq struct {
	g.Meta   `path:"/system/apis" method:"get" tags:"SystemApi" summary:"接口分页列表"`
	Page     int    `json:"page" in:"query" dc:"页码"`
	PageSize int    `json:"pageSize" in:"query" dc:"每页条数"`
	Keyword  string `json:"keyword" in:"query" dc:"接口名称/路径关键字"`
	Method   string `json:"method" in:"query" dc:"请求方法"`
	Group    string `json:"group" in:"query" dc:"分组"`
}

// ApiListRes 是接口分页列表响应。
type ApiListRes = model.ApiListResult

// ApiCreateReq 是 POST /api/v1/system/apis 的请求。
type ApiCreateReq struct {
	g.Meta `path:"/system/apis" method:"post" tags:"SystemApi" summary:"创建接口"`
	Name   string `json:"name" v:"required#请输入接口名称" dc:"接口名称"`
	Method string `json:"method" v:"required#请选择请求方法" dc:"请求方法 GET/POST/PUT/DELETE/PATCH"`
	Path   string `json:"path" v:"required#请输入接口路径" dc:"接口路径，必须以 /api/v1/ 开头"`
	Group  string `json:"group" dc:"分组，缺省取路径首段"`
	Remark string `json:"remark" dc:"备注"`
}

// ApiCreateRes 是创建接口响应。
type ApiCreateRes = model.ApiItem

// ApiUpdateReq 是 PUT /api/v1/system/apis/{id} 的请求。
type ApiUpdateReq struct {
	g.Meta `path:"/system/apis/{id}" method:"put" tags:"SystemApi" summary:"更新接口"`
	Id     int64  `json:"id" in:"path" v:"required#接口ID不能为空" dc:"接口 ID"`
	Name   string `json:"name" v:"required#请输入接口名称" dc:"接口名称"`
	Method string `json:"method" v:"required#请选择请求方法" dc:"请求方法 GET/POST/PUT/DELETE/PATCH"`
	Path   string `json:"path" v:"required#请输入接口路径" dc:"接口路径，必须以 /api/v1/ 开头"`
	Group  string `json:"group" dc:"分组，缺省取路径首段"`
	Remark string `json:"remark" dc:"备注"`
}

// ApiUpdateRes 是更新接口响应。
type ApiUpdateRes = model.ApiItem

// ApiDeleteReq 是 DELETE /api/v1/system/apis/{id} 的请求。
type ApiDeleteReq struct {
	g.Meta `path:"/system/apis/{id}" method:"delete" tags:"SystemApi" summary:"删除接口"`
	Id     int64 `json:"id" in:"path" v:"required#接口ID不能为空" dc:"接口 ID"`
}

// ApiDeleteRes 是删除接口响应（{}）。
type ApiDeleteRes = model.Empty

// ApiSyncReq 是 POST /api/v1/system/apis/sync 的请求。
type ApiSyncReq struct {
	g.Meta `path:"/system/apis/sync" method:"post" tags:"SystemApi" summary:"同步已注册路由"`
}

// ApiSyncRes 是路由同步结果响应。
type ApiSyncRes = model.ApiSyncResult
