// 文件约定：
//   - 职责：系统菜单模块的树节点 DTO。
//   - 修改入口：菜单字段契约变化时修改本文件并同步 docs/extension.md、前端路由类型（阶段 4）。
//   - 禁止事项：不要直接暴露数据库内部字段；不要绕过菜单服务改树结构契约。
//   - 相关文档：docs/extension.md、docs/database.md
package model

import "github.com/gogf/gf/v2/os/gtime"

// MenuItem 是菜单树节点（含 cl_menu 全字段与 children）。
type MenuItem struct {
	Id               int64       `json:"id"`
	ParentId         int64       `json:"parentId"`
	Type             string      `json:"type"`
	Name             string      `json:"name"`
	Path             string      `json:"path"`
	Component        string      `json:"component"`
	Redirect         string      `json:"redirect"`
	Icon             string      `json:"icon"`
	OrderNo          int         `json:"orderNo"`
	Permission       string      `json:"permission"`
	Status           int         `json:"status"`
	Hidden           int         `json:"hidden"`
	KeepAlive        int         `json:"keepAlive"`
	AffixTab         int         `json:"affixTab"`
	ForbiddenVisible int         `json:"forbiddenVisible"`
	CreatedAt        *gtime.Time `json:"createdAt"`
	UpdatedAt        *gtime.Time `json:"updatedAt"`
	Children         []*MenuItem `json:"children,omitempty"`
}
