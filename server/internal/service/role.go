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
	IRole interface {
		// List 返回角色分页列表，支持 code/name 关键字与状态过滤，按 sort 升序、id 升序。
		List(ctx context.Context, req *v1.RoleListReq) (res *v1.RoleListRes, err error)
		// Get 返回单个角色；不存在时返回 40400。
		Get(ctx context.Context, req *v1.RoleGetReq) (res *v1.RoleGetRes, err error)
		// Create 校验编码唯一与名称必填后创建角色。
		Create(ctx context.Context, req *v1.RoleCreateReq) (res *v1.RoleCreateRes, err error)
		// Update 更新角色字段；禁止修改内置角色（super_admin/admin/user）的 code，禁止禁用 super_admin，编码唯一忽略自身。
		Update(ctx context.Context, req *v1.RoleUpdateReq) (res *v1.RoleUpdateRes, err error)
		// Delete 拒绝删除内置角色（super_admin/admin/user），并在事务中清理角色及用户/菜单/API 关联。
		Delete(ctx context.Context, req *v1.RoleDeleteReq) (res *v1.RoleDeleteRes, err error)
		// GetMenus 返回角色已绑定的菜单 id（升序）；角色不存在时返回 40400。
		GetMenus(ctx context.Context, req *v1.RoleMenusReq) (res *v1.RoleMenusRes, err error)
		// UpdateMenus 以请求中的 menuIds 替换角色菜单绑定，过滤不存在与重复 id。
		UpdateMenus(ctx context.Context, req *v1.RoleUpdateMenusReq) (res *v1.RoleUpdateMenusRes, err error)
		// GetApis 返回角色已绑定的 API id（升序）；角色不存在时返回 40400。
		GetApis(ctx context.Context, req *v1.RoleApisReq) (res *v1.RoleApisRes, err error)
		// UpdateApis 以请求中的 apiIds 替换角色 API 绑定，过滤不存在与重复 id。
		UpdateApis(ctx context.Context, req *v1.RoleUpdateApisReq) (res *v1.RoleUpdateApisRes, err error)
	}
)

var (
	localRole IRole
)

func Role() IRole {
	if localRole == nil {
		panic("implement not found for interface IRole, forgot register?")
	}
	return localRole
}

func RegisterRole(i IRole) {
	localRole = i
}
