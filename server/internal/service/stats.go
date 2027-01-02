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
	IStats interface {
		// Get 返回五项计数：用户排除软删除、示例文章排除软删除，角色/菜单/接口全表计数。
		Get(ctx context.Context) (res *v1.StatsRes, err error)
	}
)

var (
	localStats IStats
)

func Stats() IStats {
	if localStats == nil {
		panic("implement not found for interface IStats, forgot register?")
	}
	return localStats
}

func RegisterStats(i IStats) {
	localStats = i
}
