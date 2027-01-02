// 文件约定（详见 docs/extension.md 与 docs/architecture.md 的鉴权链路）：
//   - 职责：创建 auth 控制器实例并返回 api/auth.IAuthV1 接口。
//   - 该改哪里：接口入参/出参在 server/api/auth/v1/auth.go；业务实现只在 server/internal/logic/auth/；
//     新增方法时在 v1/auth.go 定义 Req/Res 后重新运行 gf gen ctrl -m 并在此实现。
//   - 禁止事项：controller 不直接写 SQL、不拼装业务规则、不要手改 api/auth/auth.go 生成接口；
//     除 /auth/refresh 按设计直接写纯字符串外，一律返回 Res 由 Response 中间件统一包装。
//   - 相关文档：docs/extension.md、docs/architecture.md、docs/backend.md、docs/permissions.md
package auth

import (
	"github.com/chang110/clavis/api/auth"
)

type ControllerV1 struct{}

func NewV1() auth.IAuthV1 {
	return &ControllerV1{}
}
