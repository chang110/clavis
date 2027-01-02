// 文件约定（详见 docs/extension.md、docs/backend.md 与 docs/permissions.md）：
//   - 职责：系统角色管理 API 的入参/出参定义（分页查询、详情、创建、更新、删除、菜单与 API 分配）。
//   - 该改哪里：字段/校验/路径变更只改本文件，并同步 docs/extension.md、前端 API 类型；
//     权限码变化同步 docs/permissions.md 与 seed_system.go；新增方法在 logic/role 与 controller/system 实现。
//   - 禁止事项：g.Meta 的 path 必须写完整相对路径（含 /system/roles 前缀，Bind 不会按包名推导前缀）；
//     入参必须带 v: 校验且使用中文提示；分配接口只接受 id 数组并过滤不存在的目标，不要暴露内部关联表。
//   - 相关文档：docs/extension.md、docs/backend.md、docs/permissions.md、docs/database.md
package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/chang110/clavis/internal/model"
)

// RoleListReq 是 GET /api/v1/system/roles 的请求。
type RoleListReq struct {
	g.Meta   `path:"/system/roles" method:"get" tags:"SystemRole" summary:"角色列表"`
	Page     int    `json:"page" in:"query" dc:"页码"`
	PageSize int    `json:"pageSize" in:"query" dc:"每页条数"`
	Keyword  string `json:"keyword" in:"query" dc:"角色编码/名称关键字"`
	Status   *int   `json:"status" in:"query" dc:"状态 0禁用 1启用"`
}

// RoleListRes 是角色分页列表响应。
type RoleListRes = model.RoleListResult

// RoleGetReq 是 GET /api/v1/system/roles/{id} 的请求。
type RoleGetReq struct {
	g.Meta `path:"/system/roles/{id}" method:"get" tags:"SystemRole" summary:"角色详情"`
	Id     int64 `json:"id" in:"path" v:"required#角色ID不能为空" dc:"角色 ID"`
}

// RoleGetRes 是角色详情响应。
type RoleGetRes = model.RoleItem

// RoleCreateReq 是 POST /api/v1/system/roles 的请求。
type RoleCreateReq struct {
	g.Meta `path:"/system/roles" method:"post" tags:"SystemRole" summary:"创建角色"`
	Code   string `json:"code" v:"required#请输入角色编码" dc:"角色编码"`
	Name   string `json:"name" v:"required#请输入角色名称" dc:"角色名称"`
	Sort   int    `json:"sort" dc:"排序值，升序"`
	Status *int   `json:"status" dc:"状态 0禁用 1启用，缺省为 1"`
	Remark string `json:"remark" dc:"备注"`
}

// RoleCreateRes 是创建角色响应。
type RoleCreateRes = model.RoleItem

// RoleUpdateReq 是 PUT /api/v1/system/roles/{id} 的请求。
type RoleUpdateReq struct {
	g.Meta `path:"/system/roles/{id}" method:"put" tags:"SystemRole" summary:"更新角色"`
	Id     int64  `json:"id" in:"path" v:"required#角色ID不能为空" dc:"角色 ID"`
	Code   string `json:"code" v:"required#请输入角色编码" dc:"角色编码"`
	Name   string `json:"name" v:"required#请输入角色名称" dc:"角色名称"`
	Sort   int    `json:"sort" dc:"排序值，升序"`
	Status *int   `json:"status" dc:"状态 0禁用 1启用，缺省保持当前状态"`
	Remark string `json:"remark" dc:"备注"`
}

// RoleUpdateRes 是更新角色响应。
type RoleUpdateRes = model.RoleItem

// RoleDeleteReq 是 DELETE /api/v1/system/roles/{id} 的请求。
type RoleDeleteReq struct {
	g.Meta `path:"/system/roles/{id}" method:"delete" tags:"SystemRole" summary:"删除角色"`
	Id     int64 `json:"id" in:"path" v:"required#角色ID不能为空" dc:"角色 ID"`
}

// RoleDeleteRes 是删除角色响应（{}）。
type RoleDeleteRes = model.Empty

// RoleMenusReq 是 GET /api/v1/system/roles/{id}/menus 的请求。
type RoleMenusReq struct {
	g.Meta `path:"/system/roles/{id}/menus" method:"get" tags:"SystemRole" summary:"查询角色菜单绑定"`
	Id     int64 `json:"id" in:"path" v:"required#角色ID不能为空" dc:"角色 ID"`
}

// RoleMenusRes 是角色已绑定菜单 id 列表响应。
type RoleMenusRes = model.RoleMenusResult

// RoleUpdateMenusReq 是 PUT /api/v1/system/roles/{id}/menus 的请求。
type RoleUpdateMenusReq struct {
	g.Meta  `path:"/system/roles/{id}/menus" method:"put" tags:"SystemRole" summary:"更新角色菜单绑定"`
	Id      int64   `json:"id" in:"path" v:"required#角色ID不能为空" dc:"角色 ID"`
	MenuIds []int64 `json:"menuIds" dc:"菜单 ID 列表，不存在的忽略"`
}

// RoleUpdateMenusRes 是更新角色菜单绑定响应（{}）。
type RoleUpdateMenusRes = model.Empty

// RoleApisReq 是 GET /api/v1/system/roles/{id}/apis 的请求。
type RoleApisReq struct {
	g.Meta `path:"/system/roles/{id}/apis" method:"get" tags:"SystemRole" summary:"查询角色 API 绑定"`
	Id     int64 `json:"id" in:"path" v:"required#角色ID不能为空" dc:"角色 ID"`
}

// RoleApisRes 是角色已绑定 API id 列表响应。
type RoleApisRes = model.RoleApisResult

// RoleUpdateApisReq 是 PUT /api/v1/system/roles/{id}/apis 的请求。
type RoleUpdateApisReq struct {
	g.Meta `path:"/system/roles/{id}/apis" method:"put" tags:"SystemRole" summary:"更新角色 API 绑定"`
	Id     int64   `json:"id" in:"path" v:"required#角色ID不能为空" dc:"角色 ID"`
	ApiIds []int64 `json:"apiIds" dc:"API ID 列表，不存在的忽略"`
}

// RoleUpdateApisRes 是更新角色 API 绑定响应（{}）。
type RoleUpdateApisRes = model.Empty
