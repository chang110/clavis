// 文件约定（详见 docs/extension.md 与 docs/architecture.md）：
//   - 职责：example 模块 controller 构造与 IExampleV1 接口实现入口。
//   - 该改哪里：路由在 server/internal/cmd/router.go 绑定 example.NewV1()；接口由 api/example/example.go 生成。
//   - 禁止事项：不要绕过 service 层直接访问数据库；不要修改生成接口文件 api/example/example.go。
//   - 相关文档：docs/extension.md、docs/backend.md、docs/architecture.md
package example

import (
	"github.com/chang110/clavis/api/example"
)

// ControllerV1 实现 api/example.IExampleV1，方法仅转发到 internal/service。
type ControllerV1 struct{}

// NewV1 创建 example 模块 controller，供 router.go 分组绑定。
func NewV1() example.IExampleV1 {
	return &ControllerV1{}
}
