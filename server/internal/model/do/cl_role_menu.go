// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// ClRoleMenu is the golang structure of table cl_role_menu for DAO operations like Where/Data.
type ClRoleMenu struct {
	g.Meta    `orm:"table:cl_role_menu, do:true"`
	Id        any         //
	RoleId    any         //
	MenuId    any         //
	CreatedAt *gtime.Time //
}
