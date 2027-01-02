// 文件约定（详见 docs/extension.md 与 docs/architecture.md）：
//   - 职责：example 模块 controller 包声明（按业务实体拆分 example_v1_<entity>.go）。
//   - 该改哪里：新增实体接口文件由 gf gen ctrl -m 生成；业务逻辑在 internal/logic/<entity>，不要写在本包。
//   - 禁止事项：不要手改 api/example/example.go（由 gf gen ctrl 生成）；controller 只做参数转发。
//   - 相关文档：docs/extension.md、docs/backend.md、docs/architecture.md
package example
