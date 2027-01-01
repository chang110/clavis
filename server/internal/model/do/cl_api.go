// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// ClApi is the golang structure of table cl_api for DAO operations like Where/Data.
type ClApi struct {
	g.Meta    `orm:"table:cl_api, do:true"`
	Id        any         //
	Name      any         //
	Method    any         //
	Path      any         //
	Group     any         //
	Remark    any         //
	CreatedAt *gtime.Time //
	UpdatedAt *gtime.Time //
}
