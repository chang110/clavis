// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// ClRoleApi is the golang structure of table cl_role_api for DAO operations like Where/Data.
type ClRoleApi struct {
	g.Meta    `orm:"table:cl_role_api, do:true"`
	Id        any         //
	RoleId    any         //
	ApiId     any         //
	CreatedAt *gtime.Time //
}
