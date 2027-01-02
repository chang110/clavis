// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"

	v1 "github.com/chang110/clavis/api/system/v1"
)

type (
	IUser interface {
		// List 返回排除软删除用户的分页列表，支持关键字、状态、角色过滤，按 id 倒序。
		List(ctx context.Context, req *v1.UserListReq) (res *v1.UserListRes, err error)
		// Get 返回单个未删除用户及其角色绑定；不存在时返回 40400。
		Get(ctx context.Context, req *v1.UserGetReq) (res *v1.UserGetRes, err error)
		// Create 校验用户名唯一（含软删除行）、角色存在与密码后创建用户及角色绑定。
		Create(ctx context.Context, req *v1.UserCreateReq) (res *v1.UserCreateRes, err error)
		// Update 更新可改字段与角色绑定；内置 admin 必须保持启用并保留 super_admin 角色。
		Update(ctx context.Context, req *v1.UserUpdateReq) (res *v1.UserUpdateRes, err error)
		// Delete 软删除用户并清理角色绑定；拒绝删除当前登录用户与内置 admin。
		Delete(ctx context.Context, req *v1.UserDeleteReq) (res *v1.UserDeleteRes, err error)
		// ResetPassword 校验存在与密码长度后以 bcrypt cost 10 更新密码。
		ResetPassword(ctx context.Context, req *v1.UserResetPasswordReq) (res *v1.UserResetPasswordRes, err error)
		// UpdateStatus 更新用户启停用状态（仅 0/1）；禁止禁用内置 admin。
		UpdateStatus(ctx context.Context, req *v1.UserUpdateStatusReq) (res *v1.UserUpdateStatusRes, err error)
	}
)

var (
	localUser IUser
)

func User() IUser {
	if localUser == nil {
		panic("implement not found for interface IUser, forgot register?")
	}
	return localUser
}

func RegisterUser(i IUser) {
	localUser = i
}
