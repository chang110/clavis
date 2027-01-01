// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// ClUserRole is the golang structure of table cl_user_role for DAO operations like Where/Data.
type ClUserRole struct {
	g.Meta    `orm:"table:cl_user_role, do:true"`
	Id        any         //
	UserId    any         //
	RoleId    any         //
	CreatedAt *gtime.Time //
}
