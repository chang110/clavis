// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// ClRoleMenu is the golang structure for table cl_role_menu.
type ClRoleMenu struct {
	Id        int         `json:"id"        orm:"id"         ` //
	RoleId    int64       `json:"roleId"    orm:"role_id"    ` //
	MenuId    int64       `json:"menuId"    orm:"menu_id"    ` //
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" ` //
}
