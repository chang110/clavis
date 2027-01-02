// 文件约定（详见 docs/extension.md、docs/backend.md 与 docs/permissions.md）：
//   - 职责：系统用户管理 API 的入参/出参定义（分页查询、详情、创建、更新、删除、重置密码、启停用）。
//   - 该改哪里：字段/校验/路径变更只改本文件，并同步 docs/extension.md、前端 API 类型；
//     权限码变化同步 docs/permissions.md 与 seed_system.go；新增方法在 logic/system/user 与 controller/system 实现。
//   - 禁止事项：g.Meta 的 path 必须写完整相对路径（含 /system/users 前缀，Bind 不会按包名推导前缀）；
//     入参必须带 v: 校验且使用中文提示；不要在请求/响应中暴露 password 哈希；更新接口不得包含 username/password。
//   - 相关文档：docs/extension.md、docs/backend.md、docs/permissions.md、docs/database.md
package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/chang110/clavis/internal/model"
)

// UserListReq 是 GET /api/v1/system/users 的请求。
type UserListReq struct {
	g.Meta   `path:"/system/users" method:"get" tags:"SystemUser" summary:"用户列表"`
	Page     int    `json:"page" in:"query" dc:"页码"`
	PageSize int    `json:"pageSize" in:"query" dc:"每页条数"`
	Keyword  string `json:"keyword" in:"query" dc:"用户名/昵称/邮箱/手机号关键字"`
	Status   *int   `json:"status" in:"query" dc:"状态 0禁用 1启用"`
	RoleId   int64  `json:"roleId" in:"query" dc:"角色 ID"`
}

// UserListRes 是用户分页列表响应。
type UserListRes = model.UserListResult

// UserGetReq 是 GET /api/v1/system/users/{id} 的请求。
type UserGetReq struct {
	g.Meta `path:"/system/users/{id}" method:"get" tags:"SystemUser" summary:"用户详情"`
	Id     int64 `json:"id" in:"path" v:"required#用户ID不能为空" dc:"用户 ID"`
}

// UserGetRes 是用户详情响应。
type UserGetRes = model.UserItem

// UserCreateReq 是 POST /api/v1/system/users 的请求。
type UserCreateReq struct {
	g.Meta   `path:"/system/users" method:"post" tags:"SystemUser" summary:"创建用户"`
	Username string  `json:"username" v:"required|length:3,32#请输入用户名|用户名长度必须在3到32位之间" dc:"用户名"`
	Password string  `json:"password" v:"required|length:6,64#请输入密码|密码长度必须在6到64位之间" dc:"初始密码"`
	Nickname string  `json:"nickname" dc:"昵称"`
	Avatar   string  `json:"avatar" dc:"头像地址"`
	Email    string  `json:"email" dc:"邮箱"`
	Phone    string  `json:"phone" dc:"手机号"`
	Status   *int    `json:"status" dc:"状态 0禁用 1启用，缺省为 1"`
	Remark   string  `json:"remark" dc:"备注"`
	RoleIds  []int64 `json:"roleIds" dc:"角色 ID 列表"`
}

// UserCreateRes 是创建用户响应。
type UserCreateRes = model.UserItem

// UserUpdateReq 是 PUT /api/v1/system/users/{id} 的请求；不包含 username/password。
type UserUpdateReq struct {
	g.Meta   `path:"/system/users/{id}" method:"put" tags:"SystemUser" summary:"更新用户"`
	Id       int64   `json:"id" in:"path" v:"required#用户ID不能为空" dc:"用户 ID"`
	Nickname string  `json:"nickname" dc:"昵称"`
	Avatar   string  `json:"avatar" dc:"头像地址"`
	Email    string  `json:"email" dc:"邮箱"`
	Phone    string  `json:"phone" dc:"手机号"`
	Status   *int    `json:"status" dc:"状态 0禁用 1启用，缺省保持当前状态"`
	Remark   string  `json:"remark" dc:"备注"`
	RoleIds  []int64 `json:"roleIds" dc:"角色 ID 列表，缺省不修改绑定"`
}

// UserUpdateRes 是更新用户响应。
type UserUpdateRes = model.UserItem

// UserDeleteReq 是 DELETE /api/v1/system/users/{id} 的请求。
type UserDeleteReq struct {
	g.Meta `path:"/system/users/{id}" method:"delete" tags:"SystemUser" summary:"删除用户"`
	Id     int64 `json:"id" in:"path" v:"required#用户ID不能为空" dc:"用户 ID"`
}

// UserDeleteRes 是删除用户响应（{}）。
type UserDeleteRes = model.Empty

// UserResetPasswordReq 是 PUT /api/v1/system/users/{id}/password 的请求。
type UserResetPasswordReq struct {
	g.Meta   `path:"/system/users/{id}/password" method:"put" tags:"SystemUser" summary:"重置用户密码"`
	Id       int64  `json:"id" in:"path" v:"required#用户ID不能为空" dc:"用户 ID"`
	Password string `json:"password" v:"required|length:6,64#请输入密码|密码长度必须在6到64位之间" dc:"新密码"`
}

// UserResetPasswordRes 是重置密码响应（{}）。
type UserResetPasswordRes = model.Empty

// UserUpdateStatusReq 是 PUT /api/v1/system/users/{id}/status 的请求。
type UserUpdateStatusReq struct {
	g.Meta `path:"/system/users/{id}/status" method:"put" tags:"SystemUser" summary:"启用/禁用用户"`
	Id     int64 `json:"id" in:"path" v:"required#用户ID不能为空" dc:"用户 ID"`
	Status *int  `json:"status" dc:"状态 0禁用 1启用"`
}

// UserUpdateStatusRes 是启停用响应（{}）。
type UserUpdateStatusRes = model.Empty
