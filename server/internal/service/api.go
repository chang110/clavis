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
	IApi interface {
		// List 返回接口分页列表，支持 keyword(name/path)、method、group 过滤，按 id 降序。
		List(ctx context.Context, req *v1.ApiListReq) (res *v1.ApiListRes, err error)
		// Create 校验名称/方法/路径与唯一性后创建接口；method 自动转大写，group 缺省取路径首段。
		Create(ctx context.Context, req *v1.ApiCreateReq) (res *v1.ApiCreateRes, err error)
		// Update 更新接口字段；唯一性校验忽略自身，method/path 规则与创建一致。
		Update(ctx context.Context, req *v1.ApiUpdateReq) (res *v1.ApiUpdateRes, err error)
		// Delete 删除接口并清理角色 API 绑定；不存在时返回 40400。
		Delete(ctx context.Context, req *v1.ApiDeleteReq) (res *v1.ApiDeleteRes, err error)
		// Sync 扫描当前请求所用 server 的已注册路由并补齐 cl_api，随后确保默认角色 API 绑定。
		Sync(ctx context.Context, req *v1.ApiSyncReq) (res *v1.ApiSyncRes, err error)
	}
)

var (
	localApi IApi
)

func Api() IApi {
	if localApi == nil {
		panic("implement not found for interface IApi, forgot register?")
	}
	return localApi
}

func RegisterApi(i IApi) {
	localApi = i
}
