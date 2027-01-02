// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"

	v1 "github.com/chang110/clavis/api/auth/v1"
)

type (
	IAuth interface {
		// Login 校验用户名与密码，成功后签发 access/refresh token 并下发 refresh Cookie。
		Login(ctx context.Context, req *v1.LoginReq) (res *v1.LoginRes, err error)
		// Refresh 从 Cookie 校验 refresh token，轮换后返回新的 access token 纯字符串。
		Refresh(ctx context.Context, req *v1.RefreshReq) (res *v1.RefreshRes, err error)
		// Logout 吊销当前 access/refresh token 并清除 refresh Cookie；无效或缺失的令牌忽略。
		Logout(ctx context.Context, req *v1.LogoutReq) (res *v1.LogoutRes, err error)
		// Codes 返回当前用户所有启用角色绑定菜单节点的非空权限码（去重、排序、非 nil）。
		Codes(ctx context.Context, req *v1.CodesReq) (res *v1.CodesRes, err error)
		// UserInfo 返回当前登录用户的基础信息、启用角色与首页路径。
		UserInfo(ctx context.Context, req *v1.UserInfoReq) (res *v1.UserInfoRes, err error)
		// MenuAll 按当前用户启用角色绑定的菜单并集构造 Vben 后端路由树（不包含 button 节点）。
		MenuAll(ctx context.Context, req *v1.MenuAllReq) (res *v1.MenuAllRes, err error)
	}
)

var (
	localAuth IAuth
)

func Auth() IAuth {
	if localAuth == nil {
		panic("implement not found for interface IAuth, forgot register?")
	}
	return localAuth
}

func RegisterAuth(i IAuth) {
	localAuth = i
}
