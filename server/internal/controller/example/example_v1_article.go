// 文件约定（详见 docs/extension.md、docs/backend.md 与 docs/permissions.md）：
//   - 职责：示例文章 controller，只做参数转发到 service.Article()。
//   - 该改哪里：接口定义改 api/example/v1/article.go，业务逻辑改 internal/logic/example/article.go；
//     权限码与角色绑定在 seed_system.go 与 docs/permissions.md 维护。
//   - 禁止事项：不要在 controller 写业务/SQL；不要修改生成接口 api/example/example.go。
//   - 相关文档：docs/extension.md、docs/backend.md、docs/permissions.md、docs/architecture.md
package example

import (
	"context"

	"github.com/chang110/clavis/api/example/v1"
	"github.com/chang110/clavis/internal/service"
)

// ArticleList 转发文章列表请求。
func (c *ControllerV1) ArticleList(ctx context.Context, req *v1.ArticleListReq) (res *v1.ArticleListRes, err error) {
	return service.Article().List(ctx, req)
}

// ArticleGet 转发文章详情请求。
func (c *ControllerV1) ArticleGet(ctx context.Context, req *v1.ArticleGetReq) (res *v1.ArticleGetRes, err error) {
	return service.Article().Get(ctx, req)
}

// ArticleCreate 转发创建文章请求。
func (c *ControllerV1) ArticleCreate(ctx context.Context, req *v1.ArticleCreateReq) (res *v1.ArticleCreateRes, err error) {
	return service.Article().Create(ctx, req)
}

// ArticleUpdate 转发更新文章请求。
func (c *ControllerV1) ArticleUpdate(ctx context.Context, req *v1.ArticleUpdateReq) (res *v1.ArticleUpdateRes, err error) {
	return service.Article().Update(ctx, req)
}

// ArticleDelete 转发删除文章请求。
func (c *ControllerV1) ArticleDelete(ctx context.Context, req *v1.ArticleDeleteReq) (res *v1.ArticleDeleteRes, err error) {
	return service.Article().Delete(ctx, req)
}
