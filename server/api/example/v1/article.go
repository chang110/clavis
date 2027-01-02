// 文件约定（详见 docs/extension.md、docs/backend.md 与 docs/permissions.md）：
//   - 职责：示例文章模块 API 的入参/出参定义（文章列表、详情、创建、更新、删除）。
//   - 该改哪里：字段/校验/路径变更只改本文件，并同步 docs/extension.md 与前端 API 类型；
//     权限码变化同步 docs/permissions.md 与 seed_system.go；业务实现在 internal/logic/example/article.go，
//     controller 在 internal/controller/example/。
//   - 禁止事项：g.Meta 的 path 必须写完整相对路径（/example/articles、/example/articles/{id}，
//     Bind 不会按包名推导前缀）；入参必须带 v: 校验且使用中文提示；文章状态只能为 0 或 1；
//     不要在 DTO 暴露内部表结构或 deletedAt。
//   - 相关文档：docs/extension.md、docs/backend.md、docs/permissions.md、docs/database.md
package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/chang110/clavis/internal/model"
)

// ArticleListReq 是 GET /api/v1/example/articles 的请求。
type ArticleListReq struct {
	g.Meta   `path:"/example/articles" method:"get" tags:"ExampleArticle" summary:"文章列表"`
	Page     int    `json:"page" in:"query" dc:"页码"`
	PageSize int    `json:"pageSize" in:"query" dc:"每页数量"`
	Keyword  string `json:"keyword" in:"query" dc:"标题关键字"`
	Category string `json:"category" in:"query" dc:"分类编码"`
	Status   *int   `json:"status" in:"query" dc:"状态 0禁用 1启用"`
}

// ArticleListRes 是文章分页列表响应。
type ArticleListRes = model.ArticleListResult

// ArticleGetReq 是 GET /api/v1/example/articles/{id} 的请求。
type ArticleGetReq struct {
	g.Meta `path:"/example/articles/{id}" method:"get" tags:"ExampleArticle" summary:"文章详情"`
	Id     int64 `json:"id" in:"path" v:"required#文章ID不能为空" dc:"文章 ID"`
}

// ArticleGetRes 是文章详情响应。
type ArticleGetRes = model.ArticleItem

// ArticleCreateReq 是 POST /api/v1/example/articles 的请求。
type ArticleCreateReq struct {
	g.Meta   `path:"/example/articles" method:"post" tags:"ExampleArticle" summary:"创建文章"`
	Title    string `json:"title" v:"required#请输入文章标题" dc:"文章标题"`
	Category string `json:"category" dc:"分类编码"`
	Author   string `json:"author" dc:"作者"`
	Content  string `json:"content" dc:"正文"`
	Status   *int   `json:"status" dc:"状态 0禁用 1启用，缺省为 1"`
}

// ArticleCreateRes 是创建文章响应。
type ArticleCreateRes = model.ArticleItem

// ArticleUpdateReq 是 PUT /api/v1/example/articles/{id} 的请求。
type ArticleUpdateReq struct {
	g.Meta   `path:"/example/articles/{id}" method:"put" tags:"ExampleArticle" summary:"更新文章"`
	Id       int64  `json:"id" in:"path" v:"required#文章ID不能为空" dc:"文章 ID"`
	Title    string `json:"title" v:"required#请输入文章标题" dc:"文章标题"`
	Category string `json:"category" dc:"分类编码"`
	Status   *int   `json:"status" v:"required#请选择文章状态" dc:"状态 0禁用 1启用，必填"`
	Author   string `json:"author" dc:"作者"`
	Content  string `json:"content" dc:"正文"`
}

// ArticleUpdateRes 是更新文章响应。
type ArticleUpdateRes = model.ArticleItem

// ArticleDeleteReq 是 DELETE /api/v1/example/articles/{id} 的请求。
type ArticleDeleteReq struct {
	g.Meta `path:"/example/articles/{id}" method:"delete" tags:"ExampleArticle" summary:"删除文章"`
	Id     int64 `json:"id" in:"path" v:"required#文章ID不能为空" dc:"文章 ID"`
}

// ArticleDeleteRes 是删除文章响应（{}），删除为软删除。
type ArticleDeleteRes = model.Empty
