// 文件约定（详见 docs/extension.md、docs/backend.md 与 docs/permissions.md）：
//   - 职责：首页统计 API 的入参/出参定义（GET /api/v1/system/stats，登录即可）。
//   - 该改哪里：统计字段或口径变化改本文件与 internal/logic/stats/stats.go，并同步 docs/extension.md、docs/backend.md；
//     统计接口为登录即可接口，权限白名单维护在 internal/middleware/permission.go。
//   - 禁止事项：不要把统计接口登记为按钮权限接口；不要在 DTO 中加入未声明的统计字段。
//   - 相关文档：docs/extension.md、docs/backend.md、docs/permissions.md、docs/architecture.md
package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/chang110/clavis/internal/model"
)

// StatsReq 是 GET /api/v1/system/stats 的请求。
type StatsReq struct {
	g.Meta `path:"/system/stats" method:"get" tags:"SystemStats" summary:"首页统计"`
}

// StatsRes 是首页统计响应。
type StatsRes = model.Stats
