// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// ClUser is the golang structure of table cl_user for DAO operations like Where/Data.
type ClUser struct {
	g.Meta    `orm:"table:cl_user, do:true"`
	Id        any         //
	Username  any         //
	Password  any         //
	Nickname  any         //
	Avatar    any         //
	Email     any         //
	Phone     any         //
	Status    any         //
	Remark    any         //
	CreatedAt *gtime.Time //
	UpdatedAt *gtime.Time //
	DeletedAt *gtime.Time //
}
