// 文件约定：
//   - 职责：系统用户模块的列表与详情 DTO。
//   - 修改入口：用户字段契约变化时修改本文件并同步 docs/extension.md、前端类型（阶段 4）。
//   - 禁止事项：不得包含 password；不要用 entity 直接作为 API 响应。
//   - 相关文档：docs/extension.md、docs/database.md
package model

import "github.com/gogf/gf/v2/os/gtime"

// UserItem 是用户列表与详情项（不含密码）。
type UserItem struct {
	Id        int64       `json:"id"`
	Username  string      `json:"username"`
	Nickname  string      `json:"nickname"`
	Avatar    string      `json:"avatar"`
	Email     string      `json:"email"`
	Phone     string      `json:"phone"`
	Status    int         `json:"status"`
	Remark    string      `json:"remark"`
	RoleIds   []int64     `json:"roleIds"`
	CreatedAt *gtime.Time `json:"createdAt"`
	UpdatedAt *gtime.Time `json:"updatedAt"`
}

// UserListResult 是用户分页列表响应数据。
type UserListResult struct {
	List     []*UserItem `json:"list"`
	Total    int         `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"pageSize"`
}
