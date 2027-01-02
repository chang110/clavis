// 文件约定（详见 docs/architecture.md、docs/backend.md 与 docs/extension.md）：
//   - 职责：首页统计业务逻辑，汇总用户、角色、菜单、接口、示例文章五项计数。
//   - 该改哪里：统计口径变化改本文件并同步 internal/model/stats.go、api/system/v1/stats.go 与 docs/backend.md；
//     service 接口由 gf gen service 生成，controller 在 internal/controller/system/system_v1_stats.go。
//   - 禁止事项：不要在控制器直接用 g.DB() 计数；不要绕过 GoFrame ORM 写方言 SQL；
//     userCount/articleCount 必须排除软删除行（deleted_at 非空）；统计接口为登录即可接口。
//   - 相关文档：docs/extension.md、docs/backend.md、docs/permissions.md、docs/database.md、docs/architecture.md
package stats

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"

	v1 "github.com/chang110/clavis/api/system/v1"
	"github.com/chang110/clavis/internal/service"
)

type sStats struct{}

var statsService = &sStats{}

// New 返回统计逻辑实例；service.RegisterStats 在 init 中注册。
func New() *sStats {
	return statsService
}

func init() {
	service.RegisterStats(New())
}

// Get 返回五项计数：用户排除软删除、示例文章排除软删除，角色/菜单/接口全表计数。
func (s *sStats) Get(ctx context.Context) (res *v1.StatsRes, err error) {
	userCount, err := g.DB().Model("cl_user").Ctx(ctx).WhereNull("deleted_at").Count()
	if err != nil {
		return nil, err
	}
	roleCount, err := g.DB().Model("cl_role").Ctx(ctx).Count()
	if err != nil {
		return nil, err
	}
	menuCount, err := g.DB().Model("cl_menu").Ctx(ctx).Count()
	if err != nil {
		return nil, err
	}
	apiCount, err := g.DB().Model("cl_api").Ctx(ctx).Count()
	if err != nil {
		return nil, err
	}
	articleCount, err := g.DB().Model("cl_example_article").Ctx(ctx).WhereNull("deleted_at").Count()
	if err != nil {
		return nil, err
	}
	return &v1.StatsRes{
		UserCount: userCount, RoleCount: roleCount, MenuCount: menuCount,
		ApiCount: apiCount, ArticleCount: articleCount,
	}, nil
}
