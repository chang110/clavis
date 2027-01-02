// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// ClDictData is the golang structure of table cl_dict_data for DAO operations like Where/Data.
type ClDictData struct {
	g.Meta    `orm:"table:cl_dict_data, do:true"`
	Id        any         //
	TypeCode  any         //
	Label     any         //
	Value     any         //
	Sort      any         //
	Status    any         //
	Remark    any         //
	CreatedAt *gtime.Time //
	UpdatedAt *gtime.Time //
}
