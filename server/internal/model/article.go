// 文件约定：
//   - 职责：示例文章模块的文章项与分页结果 DTO。
//   - 修改入口：文章字段契约变化时修改本文件并同步 docs/extension.md、docs/database.md。
//   - 禁止事项：不要暴露 deletedAt；不要直接返回实体。
//   - 相关文档：docs/extension.md、docs/database.md
package model

import "github.com/gogf/gf/v2/os/gtime"

// ArticleItem 是文章列表与详情项（不含 deletedAt）。
type ArticleItem struct {
	Id        int64       `json:"id"`
	Title     string      `json:"title"`
	Category  string      `json:"category"`
	Status    int         `json:"status"`
	Author    string      `json:"author"`
	Content   string      `json:"content"`
	CreatedAt *gtime.Time `json:"createdAt"`
	UpdatedAt *gtime.Time `json:"updatedAt"`
}

// ArticleListResult 是文章分页列表响应数据。
type ArticleListResult struct {
	List     []*ArticleItem `json:"list"`
	Total    int            `json:"total"`
	Page     int            `json:"page"`
	PageSize int            `json:"pageSize"`
}
