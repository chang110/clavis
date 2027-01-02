// 文件约定：
//   - 职责：系统字典类型与字典数据的项与分页结果 DTO。
//   - 修改入口：字典字段契约变化时修改本文件并同步 docs/extension.md、docs/database.md。
//   - 禁止事项：不要让 typeCode 与类型 code 失配；不要直接返回实体。
//   - 相关文档：docs/extension.md、docs/database.md
package model

import "github.com/gogf/gf/v2/os/gtime"

// DictTypeItem 是字典类型项。
type DictTypeItem struct {
	Id        int64       `json:"id"`
	Code      string      `json:"code"`
	Name      string      `json:"name"`
	Status    int         `json:"status"`
	Remark    string      `json:"remark"`
	CreatedAt *gtime.Time `json:"createdAt"`
	UpdatedAt *gtime.Time `json:"updatedAt"`
}

// DictTypeListResult 是字典类型分页列表响应数据。
type DictTypeListResult struct {
	List     []*DictTypeItem `json:"list"`
	Total    int             `json:"total"`
	Page     int             `json:"page"`
	PageSize int             `json:"pageSize"`
}

// DictDataItem 是字典数据项。
type DictDataItem struct {
	Id        int64       `json:"id"`
	TypeCode  string      `json:"typeCode"`
	Label     string      `json:"label"`
	Value     string      `json:"value"`
	Sort      int         `json:"sort"`
	Status    int         `json:"status"`
	Remark    string      `json:"remark"`
	CreatedAt *gtime.Time `json:"createdAt"`
	UpdatedAt *gtime.Time `json:"updatedAt"`
}

// DictDataListResult 是字典数据分页列表响应数据。
type DictDataListResult struct {
	List     []*DictDataItem `json:"list"`
	Total    int             `json:"total"`
	Page     int             `json:"page"`
	PageSize int             `json:"pageSize"`
}
