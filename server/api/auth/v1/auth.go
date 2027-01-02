// 文件约定（详见 docs/extension.md 与 docs/architecture.md 的鉴权链路）：
//   - 职责：认证与当前用户模块的 API 入参/出参定义（登录、刷新、登出、权限码、用户信息、菜单路由树）。
//   - 该改哪里：字段/校验/路径变更只改本文件并同步 docs/extension.md、docs/architecture.md 与前端 API 类型；
//     新接口在 server/internal/cmd/router.go 的 auth 分组绑定后自动注册。
//   - 禁止事项：g.Meta 的 path 不写 /api/v1 前缀；入参必须带 v: 校验；不要在 DTO 中放密码哈希等敏感字段。
//   - 相关文档：docs/extension.md、docs/architecture.md、docs/frontend.md、docs/superpowers/specs/2027-01-01-clavis-design.md §4.3/§4.5
package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/chang110/clavis/internal/model"
)

// LoginReq 是 POST /api/v1/auth/login 的请求。
type LoginReq struct {
	g.Meta   `path:"/auth/login" method:"post" tags:"Auth" summary:"登录"`
	Username string `json:"username" v:"required#请输入用户名" dc:"用户名"`
	Password string `json:"password" v:"required#请输入密码" dc:"密码"`
}

// LoginRes 是登录成功响应，refresh token 通过 HttpOnly Cookie 下发。
type LoginRes struct {
	AccessToken string `json:"accessToken" dc:"access token"`
}

// RefreshReq 是 POST /api/v1/auth/refresh 的请求，refresh token 从 Cookie 读取。
type RefreshReq struct {
	g.Meta `path:"/auth/refresh" method:"post" tags:"Auth" summary:"刷新 access token"`
}

// RefreshRes 为空响应；controller 直接写出新的 access token 纯字符串，不经过统一 JSON 包装。
type RefreshRes struct{}

// LogoutReq 是 POST /api/v1/auth/logout 的请求。
type LogoutReq struct {
	g.Meta `path:"/auth/logout" method:"post" tags:"Auth" summary:"登出"`
}

// LogoutRes 是登出成功响应（序列化为 {}）。
type LogoutRes = model.Empty

// CodesReq 是 GET /api/v1/auth/codes 的请求。
type CodesReq struct {
	g.Meta `path:"/auth/codes" method:"get" tags:"Auth" summary:"当前用户权限码"`
}

// CodesRes 是当前用户权限码集合（去重、非 nil 数组）。
type CodesRes []string

// UserInfoReq 是 GET /api/v1/user/info 的请求。
type UserInfoReq struct {
	g.Meta `path:"/user/info" method:"get" tags:"Auth" summary:"当前用户信息"`
}

// UserInfoRes 是当前用户信息。
type UserInfoRes = model.UserInfo

// UpdateProfileReq 是 PUT /api/v1/user/profile 的请求。
type UpdateProfileReq struct {
	g.Meta   `path:"/user/profile" method:"put" tags:"Auth" summary:"更新个人资料"`
	RealName string `json:"realName" v:"required|length:1,64#请输入昵称|昵称长度必须在1到64位之间" dc:"昵称"`
	Avatar   string `json:"avatar" dc:"头像地址"`
	Email    string `json:"email" dc:"邮箱"`
	Phone    string `json:"phone" dc:"手机号"`
}

// UpdateProfileRes 是更新个人资料后的当前用户信息。
type UpdateProfileRes = model.UserInfo

// UpdatePasswordReq 是 PUT /api/v1/user/password 的请求。
type UpdatePasswordReq struct {
	g.Meta      `path:"/user/password" method:"put" tags:"Auth" summary:"修改当前用户密码"`
	OldPassword string `json:"oldPassword" v:"required#请输入原密码" dc:"原密码"`
	NewPassword string `json:"newPassword" v:"required|length:6,64#请输入新密码|密码长度必须在6到64位之间" dc:"新密码"`
}

// UpdatePasswordRes 是修改密码响应（{}）。
type UpdatePasswordRes = model.Empty

// MenuAllReq 是 GET /api/v1/menu/all 的请求。
type MenuAllReq struct {
	g.Meta `path:"/menu/all" method:"get" tags:"Auth" summary:"当前用户菜单路由树"`
}

// MenuAllRes 是 Vben 后端路由结构的当前用户菜单树。
type MenuAllRes []*model.RouterRecord
