// 文件约定（详见 docs/extension.md 与 docs/architecture.md）：
//   - 职责：system 模块 controller 构造与 ISystemV1 接口实现入口。
//   - 该改哪里：路由在 server/internal/cmd/router.go 绑定 system.NewV1()；接口由 api/system/system.go 生成。
//   - 禁止事项：不要绕过 service 层直接访问数据库；不要修改生成接口文件 api/system/system.go。
//   - 相关文档：docs/extension.md、docs/backend.md、docs/architecture.md
package system

import (
	"github.com/chang110/clavis/api/system"
)

// ControllerV1 实现 api/system.ISystemV1，方法仅转发到 internal/service。
type ControllerV1 struct{}

// NewV1 返回 system 模块 v1 控制器。
func NewV1() system.ISystemV1 {
	return &ControllerV1{}
}
