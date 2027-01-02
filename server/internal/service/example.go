// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"

	v1 "github.com/chang110/clavis/api/example/v1"
)

type (
	IArticle interface {
		// List 分页查询未删除文章，支持标题关键字、分类与状态过滤；按 id 倒序。
		List(ctx context.Context, req *v1.ArticleListReq) (res *v1.ArticleListRes, err error)
		// Get 查询单篇未删除文章；不存在返回 40400。
		Get(ctx context.Context, req *v1.ArticleGetReq) (res *v1.ArticleGetRes, err error)
		// Create 创建文章；标题必填且非空白，status 缺省为 1，只能为 0/1。
		Create(ctx context.Context, req *v1.ArticleCreateReq) (res *v1.ArticleCreateRes, err error)
		// Update 更新未删除文章；标题必填非空白，status 必填且为 0/1；不存在或已删除返回 40400。
		Update(ctx context.Context, req *v1.ArticleUpdateReq) (res *v1.ArticleUpdateRes, err error)
		// Delete 软删除文章（写入 deleted_at）；不存在或已删除返回 40400。
		Delete(ctx context.Context, req *v1.ArticleDeleteReq) (res *v1.ArticleDeleteRes, err error)
	}
)

var (
	localArticle IArticle
)

func Article() IArticle {
	if localArticle == nil {
		panic("implement not found for interface IArticle, forgot register?")
	}
	return localArticle
}

func RegisterArticle(i IArticle) {
	localArticle = i
}
