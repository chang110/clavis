// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// ClDictType is the golang structure of table cl_dict_type for DAO operations like Where/Data.
type ClDictType struct {
	g.Meta    `orm:"table:cl_dict_type, do:true"`
	Id        any         //
	Code      any         //
	Name      any         //
	Status    any         //
	Remark    any         //
	CreatedAt *gtime.Time //
	UpdatedAt *gtime.Time //
}
