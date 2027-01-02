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
	IDict interface {
		// TypeList 分页查询字典类型，keyword 匹配 code/name，status 过滤；按 id 倒序。
		TypeList(ctx context.Context, req *v1.DictTypeListReq) (res *v1.DictTypeListRes, err error)
		// TypeCreate 创建字典类型；code/name 必填且非空白，code 唯一，status 缺省为 1。
		TypeCreate(ctx context.Context, req *v1.DictTypeCreateReq) (res *v1.DictTypeCreateRes, err error)
		// TypeUpdate 更新字典类型；code 变更时校验唯一并在事务中级联更新字典数据 type_code；status 必须为 0/1。
		TypeUpdate(ctx context.Context, req *v1.DictTypeUpdateReq) (res *v1.DictTypeUpdateRes, err error)
		// TypeDelete 事务删除字典类型及其全部字典数据。
		TypeDelete(ctx context.Context, req *v1.DictTypeDeleteReq) (res *v1.DictTypeDeleteRes, err error)
		// DataList 分页查询字典数据，可按 typeCode 精确过滤、keyword 匹配 label/value、status 过滤；按 sort/id 升序。
		DataList(ctx context.Context, req *v1.DictDataListReq) (res *v1.DictDataListRes, err error)
		// DataCreate 创建字典数据；校验类型存在、label/value 非空、(typeCode,value) 唯一，status 缺省为 1。
		DataCreate(ctx context.Context, req *v1.DictDataCreateReq) (res *v1.DictDataCreateRes, err error)
		// DataUpdate 更新字典数据；校验类型存在、(typeCode,value) 唯一忽略自身，status 必须为 0/1。
		DataUpdate(ctx context.Context, req *v1.DictDataUpdateReq) (res *v1.DictDataUpdateRes, err error)
		// DataDelete 删除字典数据；不存在返回 40400。
		DataDelete(ctx context.Context, req *v1.DictDataDeleteReq) (res *v1.DictDataDeleteRes, err error)
		// ByType 返回启用类型下 status=1 的字典数据（按 sort/id 升序）；类型不存在或禁用时返回空数组。
		ByType(ctx context.Context, req *v1.DictByTypeReq) (res *v1.DictByTypeRes, err error)
	}
)

var (
	localDict IDict
)

func Dict() IDict {
	if localDict == nil {
		panic("implement not found for interface IDict, forgot register?")
	}
	return localDict
}

func RegisterDict(i IDict) {
	localDict = i
}
