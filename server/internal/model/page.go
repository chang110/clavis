// 文件约定：
//   - 职责：分页参数归一化与分页默认值。
//   - 修改入口：需要调整分页默认值或上限时修改本文件，并同步 docs/backend.md 分页约定。
//   - 禁止事项：不要在业务逻辑重复实现分页边界；不要因超限返回校验错误。
//   - 相关文档：docs/backend.md、docs/architecture.md
package model

const (
	DefaultPage     = 1
	DefaultPageSize = 20
	MaxPageSize     = 100
)

// NormalizePage 归一化分页参数：page<1 按 1，pageSize<1 按 20，pageSize>100 按 100。
func NormalizePage(page, pageSize int) (int, int) {
	if page < 1 {
		page = DefaultPage
	}
	if pageSize < 1 {
		pageSize = DefaultPageSize
	}
	if pageSize > MaxPageSize {
		pageSize = MaxPageSize
	}
	return page, pageSize
}
