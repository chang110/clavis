// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package system

import (
	"context"

	"github.com/chang110/clavis/api/system/v1"
)

type ISystemV1 interface {
	ApiList(ctx context.Context, req *v1.ApiListReq) (res *v1.ApiListRes, err error)
	ApiCreate(ctx context.Context, req *v1.ApiCreateReq) (res *v1.ApiCreateRes, err error)
	ApiUpdate(ctx context.Context, req *v1.ApiUpdateReq) (res *v1.ApiUpdateRes, err error)
	ApiDelete(ctx context.Context, req *v1.ApiDeleteReq) (res *v1.ApiDeleteRes, err error)
	ApiSync(ctx context.Context, req *v1.ApiSyncReq) (res *v1.ApiSyncRes, err error)
	DictTypeList(ctx context.Context, req *v1.DictTypeListReq) (res *v1.DictTypeListRes, err error)
	DictTypeCreate(ctx context.Context, req *v1.DictTypeCreateReq) (res *v1.DictTypeCreateRes, err error)
	DictTypeUpdate(ctx context.Context, req *v1.DictTypeUpdateReq) (res *v1.DictTypeUpdateRes, err error)
	DictTypeDelete(ctx context.Context, req *v1.DictTypeDeleteReq) (res *v1.DictTypeDeleteRes, err error)
	DictDataList(ctx context.Context, req *v1.DictDataListReq) (res *v1.DictDataListRes, err error)
	DictDataCreate(ctx context.Context, req *v1.DictDataCreateReq) (res *v1.DictDataCreateRes, err error)
	DictDataUpdate(ctx context.Context, req *v1.DictDataUpdateReq) (res *v1.DictDataUpdateRes, err error)
	DictDataDelete(ctx context.Context, req *v1.DictDataDeleteReq) (res *v1.DictDataDeleteRes, err error)
	DictByType(ctx context.Context, req *v1.DictByTypeReq) (res *v1.DictByTypeRes, err error)
	MenuList(ctx context.Context, req *v1.MenuListReq) (res *v1.MenuListRes, err error)
	MenuGet(ctx context.Context, req *v1.MenuGetReq) (res *v1.MenuGetRes, err error)
	MenuCreate(ctx context.Context, req *v1.MenuCreateReq) (res *v1.MenuCreateRes, err error)
	MenuUpdate(ctx context.Context, req *v1.MenuUpdateReq) (res *v1.MenuUpdateRes, err error)
	MenuDelete(ctx context.Context, req *v1.MenuDeleteReq) (res *v1.MenuDeleteRes, err error)
	RoleList(ctx context.Context, req *v1.RoleListReq) (res *v1.RoleListRes, err error)
	RoleGet(ctx context.Context, req *v1.RoleGetReq) (res *v1.RoleGetRes, err error)
	RoleCreate(ctx context.Context, req *v1.RoleCreateReq) (res *v1.RoleCreateRes, err error)
	RoleUpdate(ctx context.Context, req *v1.RoleUpdateReq) (res *v1.RoleUpdateRes, err error)
	RoleDelete(ctx context.Context, req *v1.RoleDeleteReq) (res *v1.RoleDeleteRes, err error)
	RoleMenus(ctx context.Context, req *v1.RoleMenusReq) (res *v1.RoleMenusRes, err error)
	RoleUpdateMenus(ctx context.Context, req *v1.RoleUpdateMenusReq) (res *v1.RoleUpdateMenusRes, err error)
	RoleApis(ctx context.Context, req *v1.RoleApisReq) (res *v1.RoleApisRes, err error)
	RoleUpdateApis(ctx context.Context, req *v1.RoleUpdateApisReq) (res *v1.RoleUpdateApisRes, err error)
	Stats(ctx context.Context, req *v1.StatsReq) (res *v1.StatsRes, err error)
	UserList(ctx context.Context, req *v1.UserListReq) (res *v1.UserListRes, err error)
	UserGet(ctx context.Context, req *v1.UserGetReq) (res *v1.UserGetRes, err error)
	UserCreate(ctx context.Context, req *v1.UserCreateReq) (res *v1.UserCreateRes, err error)
	UserUpdate(ctx context.Context, req *v1.UserUpdateReq) (res *v1.UserUpdateRes, err error)
	UserDelete(ctx context.Context, req *v1.UserDeleteReq) (res *v1.UserDeleteRes, err error)
	UserResetPassword(ctx context.Context, req *v1.UserResetPasswordReq) (res *v1.UserResetPasswordRes, err error)
	UserUpdateStatus(ctx context.Context, req *v1.UserUpdateStatusReq) (res *v1.UserUpdateStatusRes, err error)
}
