// 文件约定（详见 docs/extension.md、docs/backend.md 与 docs/permissions.md）：
//   - 职责：首页统计 controller，只做参数转发到 service.Stats()。
//   - 该改哪里：接口定义改 api/system/v1/stats.go，业务逻辑改 internal/logic/stats/stats.go；
//     统计接口为登录即可接口，权限白名单维护在 internal/middleware/permission.go。
//   - 禁止事项：不要在 controller 写业务/SQL；不要修改生成接口 api/system/system.go。
//   - 相关文档：docs/extension.md、docs/backend.md、docs/permissions.md、docs/architecture.md
package system

import (
	"context"

	"github.com/chang110/clavis/api/system/v1"
	"github.com/chang110/clavis/internal/service"
)

// Stats 转发首页统计请求。
func (c *ControllerV1) Stats(ctx context.Context, req *v1.StatsReq) (res *v1.StatsRes, err error) {
	return service.Stats().Get(ctx)
}
