// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// ClRole is the golang structure of table cl_role for DAO operations like Where/Data.
type ClRole struct {
	g.Meta    `orm:"table:cl_role, do:true"`
	Id        any         //
	Code      any         //
	Name      any         //
	Sort      any         //
	Status    any         //
	Remark    any         //
	CreatedAt *gtime.Time //
	UpdatedAt *gtime.Time //
}
