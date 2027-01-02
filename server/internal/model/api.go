// 文件约定：
//   - 职责：系统 API 管理模块的列表、项与同步结果 DTO。
//   - 修改入口：API 字段或同步结果契约变化时修改本文件并同步 docs/extension.md。
//   - 禁止事项：不要把 HTTP 路由方法小写化；不要直接返回实体。
//   - 相关文档：docs/extension.md、docs/architecture.md
package model

import "github.com/gogf/gf/v2/os/gtime"

// ApiItem 是 API 列表与详情项。
type ApiItem struct {
	Id        int64       `json:"id"`
	Name      string      `json:"name"`
	Method    string      `json:"method"`
	Path      string      `json:"path"`
	Group     string      `json:"group"`
	Remark    string      `json:"remark"`
	CreatedAt *gtime.Time `json:"createdAt"`
	UpdatedAt *gtime.Time `json:"updatedAt"`
}

// ApiListResult 是 API 分页列表响应数据。
type ApiListResult struct {
	List     []*ApiItem `json:"list"`
	Total    int        `json:"total"`
	Page     int        `json:"page"`
	PageSize int        `json:"pageSize"`
}

// ApiSyncResult 是路由同步结果。
type ApiSyncResult struct {
	Added int `json:"added"`
}
