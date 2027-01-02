// 文件约定：
//   - 职责：首页统计 DTO。
//   - 修改入口：统计字段或口径变化时修改本文件并同步 docs/extension.md、docs/backend.md。
//   - 禁止事项：不要在 DTO 中加入额外统计口径未声明的字段。
//   - 相关文档：docs/extension.md、docs/backend.md
package model

// Stats 是 GET /system/stats 的响应数据。
type Stats struct {
	UserCount    int `json:"userCount"`
	RoleCount    int `json:"roleCount"`
	MenuCount    int `json:"menuCount"`
	ApiCount     int `json:"apiCount"`
	ArticleCount int `json:"articleCount"`
}
