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
	IMenu interface {
		// List 返回菜单树；keyword 匹配非按钮节点的名称/路径/组件，status 过滤命中节点并保留祖先。
		List(ctx context.Context, req *v1.MenuListReq) (res *v1.MenuListRes, err error)
		// Get 返回单个菜单；不存在时返回 40400。
		Get(ctx context.Context, req *v1.MenuGetReq) (res *v1.MenuGetRes, err error)
		// Create 校验类型/父节点/名称唯一/开关取值后创建菜单。
		Create(ctx context.Context, req *v1.MenuCreateReq) (res *v1.MenuCreateRes, err error)
		// Update 更新菜单；校验父节点非自身/后代，名称唯一忽略自身，状态必填，未传开关保持当前值。
		Update(ctx context.Context, req *v1.MenuUpdateReq) (res *v1.MenuUpdateRes, err error)
		// Delete 拒绝删除仍有子节点的菜单，并在事务中清理 cl_role_menu 绑定与菜单行。
		Delete(ctx context.Context, req *v1.MenuDeleteReq) (res *v1.MenuDeleteRes, err error)
	}
)

var (
	localMenu IMenu
)

func Menu() IMenu {
	if localMenu == nil {
		panic("implement not found for interface IMenu, forgot register?")
	}
	return localMenu
}

func RegisterMenu(i IMenu) {
	localMenu = i
}
