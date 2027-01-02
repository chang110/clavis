// 文件约定：
//   - 职责：系统角色模块的角色项、列表与分配结果 DTO。
//   - 修改入口：角色字段或分配响应契约变化时修改本文件并同步 docs/extension.md。
//   - 禁止事项：不要在 DTO 中暴露内部权限校验细节；不要直接用 entity 响应。
//   - 相关文档：docs/extension.md、docs/permissions.md
package model

import "github.com/gogf/gf/v2/os/gtime"

// RoleItem 是角色列表与详情项。
type RoleItem struct {
	Id        int64       `json:"id"`
	Code      string      `json:"code"`
	Name      string      `json:"name"`
	Sort      int         `json:"sort"`
	Status    int         `json:"status"`
	Remark    string      `json:"remark"`
	CreatedAt *gtime.Time `json:"createdAt"`
	UpdatedAt *gtime.Time `json:"updatedAt"`
}

// RoleListResult 是角色分页列表响应数据。
type RoleListResult struct {
	List     []*RoleItem `json:"list"`
	Total    int         `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"pageSize"`
}

// RoleMenusResult 是角色已绑定菜单 id 列表。
type RoleMenusResult struct {
	MenuIds []int64 `json:"menuIds"`
}

// RoleApisResult 是角色已绑定 API id 列表。
type RoleApisResult struct {
	ApiIds []int64 `json:"apiIds"`
}
