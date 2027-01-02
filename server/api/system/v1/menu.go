// 文件约定（详见 docs/extension.md、docs/backend.md 与 docs/permissions.md）：
//   - 职责：系统菜单管理 API 的入参/出参定义（菜单树查询、详情、创建、更新、删除）。
//   - 该改哪里：字段/校验/路径变更只改本文件，并同步 docs/extension.md、前端 API 类型；
//     权限码变化同步 docs/permissions.md 与 seed_system.go；新增方法在 logic/menu 与 controller/system 实现。
//   - 禁止事项：g.Meta 的 path 必须写完整相对路径（含 /system/menus 前缀，Bind 不会按包名推导前缀）；
//     入参必须带 v: 校验且使用中文提示；菜单状态/开关只能为 0 或 1；不要在 DTO 暴露内部表结构。
//   - 相关文档：docs/extension.md、docs/backend.md、docs/permissions.md、docs/database.md
package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/chang110/clavis/internal/model"
)

// MenuListReq 是 GET /api/v1/system/menus 的请求，返回菜单树。
type MenuListReq struct {
	g.Meta  `path:"/system/menus" method:"get" tags:"SystemMenu" summary:"菜单树"`
	Keyword string `json:"keyword" in:"query" dc:"菜单名称/路径/组件关键字"`
	Status  *int   `json:"status" in:"query" dc:"状态 0禁用 1启用"`
}

// MenuListRes 是菜单树响应。
type MenuListRes []*model.MenuItem

// MenuGetReq 是 GET /api/v1/system/menus/{id} 的请求。
type MenuGetReq struct {
	g.Meta `path:"/system/menus/{id}" method:"get" tags:"SystemMenu" summary:"菜单详情"`
	Id     int64 `json:"id" in:"path" v:"required#菜单ID不能为空" dc:"菜单 ID"`
}

// MenuGetRes 是菜单详情响应。
type MenuGetRes = model.MenuItem

// MenuCreateReq 是 POST /api/v1/system/menus 的请求。
type MenuCreateReq struct {
	g.Meta           `path:"/system/menus" method:"post" tags:"SystemMenu" summary:"创建菜单"`
	ParentId         int64  `json:"parentId" dc:"父菜单 ID，0 表示根节点"`
	Type             string `json:"type" v:"required#请选择菜单类型" dc:"类型 catalog/menu/button"`
	Name             string `json:"name" v:"required#请输入菜单名称" dc:"菜单名称"`
	Path             string `json:"path" dc:"路由路径"`
	Component        string `json:"component" dc:"组件路径"`
	Redirect         string `json:"redirect" dc:"重定向路径"`
	Icon             string `json:"icon" dc:"图标"`
	OrderNo          int    `json:"orderNo" dc:"排序值，升序"`
	Permission       string `json:"permission" dc:"权限码，按钮节点使用"`
	Status           *int   `json:"status" dc:"状态 0禁用 1启用，缺省为 1"`
	Hidden           *int   `json:"hidden" dc:"是否隐藏，缺省为 0"`
	KeepAlive        *int   `json:"keepAlive" dc:"是否缓存，缺省为 0"`
	AffixTab         *int   `json:"affixTab" dc:"是否固定标签，缺省为 0"`
	ForbiddenVisible *int   `json:"forbiddenVisible" dc:"无权限时是否可见，缺省为 0"`
}

// MenuCreateRes 是创建菜单响应。
type MenuCreateRes = model.MenuItem

// MenuUpdateReq 是 PUT /api/v1/system/menus/{id} 的请求。
type MenuUpdateReq struct {
	g.Meta           `path:"/system/menus/{id}" method:"put" tags:"SystemMenu" summary:"更新菜单"`
	Id               int64  `json:"id" in:"path" v:"required#菜单ID不能为空" dc:"菜单 ID"`
	ParentId         int64  `json:"parentId" dc:"父菜单 ID，0 表示根节点"`
	Type             string `json:"type" v:"required#请选择菜单类型" dc:"类型 catalog/menu/button"`
	Name             string `json:"name" v:"required#请输入菜单名称" dc:"菜单名称"`
	Path             string `json:"path" dc:"路由路径"`
	Component        string `json:"component" dc:"组件路径"`
	Redirect         string `json:"redirect" dc:"重定向路径"`
	Icon             string `json:"icon" dc:"图标"`
	OrderNo          int    `json:"orderNo" dc:"排序值，升序"`
	Permission       string `json:"permission" dc:"权限码，按钮节点使用"`
	Status           *int   `json:"status" dc:"状态 0禁用 1启用，必填"`
	Hidden           *int   `json:"hidden" dc:"是否隐藏，缺省保持当前值"`
	KeepAlive        *int   `json:"keepAlive" dc:"是否缓存，缺省保持当前值"`
	AffixTab         *int   `json:"affixTab" dc:"是否固定标签，缺省保持当前值"`
	ForbiddenVisible *int   `json:"forbiddenVisible" dc:"无权限时是否可见，缺省保持当前值"`
}

// MenuUpdateRes 是更新菜单响应。
type MenuUpdateRes = model.MenuItem

// MenuDeleteReq 是 DELETE /api/v1/system/menus/{id} 的请求。
type MenuDeleteReq struct {
	g.Meta `path:"/system/menus/{id}" method:"delete" tags:"SystemMenu" summary:"删除菜单"`
	Id     int64 `json:"id" in:"path" v:"required#菜单ID不能为空" dc:"菜单 ID"`
}

// MenuDeleteRes 是删除菜单响应（{}）。
type MenuDeleteRes = model.Empty
