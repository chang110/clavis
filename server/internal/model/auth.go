// 文件约定：
//   - 职责：认证模块与当前用户相关的响应 DTO（用户信息、Vben 后端路由树、空响应）。
//   - 修改入口：字段契约变更时修改本文件，并同步 docs/extension.md 与前端 API 类型（阶段 4）。
//   - 禁止事项：不要在 DTO 中放入密码哈希等敏感字段；不要直接用于数据库扫描。
//   - 相关文档：docs/extension.md、docs/architecture.md、docs/frontend.md
package model

import "github.com/gogf/gf/v2/os/gtime"

// Empty 表示无数据的成功响应（序列化为 {}）。
type Empty struct{}

// UserInfo 是 GET /user/info 的响应数据。
type UserInfo struct {
	UserId    int64       `json:"userId"`
	Username  string      `json:"username"`
	RealName  string      `json:"realName"`
	Avatar    string      `json:"avatar"`
	Email     string      `json:"email"`
	Phone     string      `json:"phone"`
	Roles     []string    `json:"roles"`
	Desc      string      `json:"desc"`
	HomePath  string      `json:"homePath"`
	CreatedAt *gtime.Time `json:"createdAt"`
}

// RouterMeta 是 Vben 后端路由 meta。
type RouterMeta struct {
	Title                    string `json:"title"`
	Icon                     string `json:"icon,omitempty"`
	Order                    int    `json:"order,omitempty"`
	AffixTab                 bool   `json:"affixTab,omitempty"`
	KeepAlive                bool   `json:"keepAlive,omitempty"`
	HideInMenu               bool   `json:"hideInMenu,omitempty"`
	MenuVisibleWithForbidden bool   `json:"menuVisibleWithForbidden,omitempty"`
}

// RouterRecord 是 GET /menu/all 返回的 Vben 后端路由节点。
type RouterRecord struct {
	Name      string          `json:"name"`
	Path      string          `json:"path"`
	Component string          `json:"component,omitempty"`
	Redirect  string          `json:"redirect,omitempty"`
	Meta      *RouterMeta     `json:"meta,omitempty"`
	Children  []*RouterRecord `json:"children,omitempty"`
}
