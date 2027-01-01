// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// ClUserRole is the golang structure for table cl_user_role.
type ClUserRole struct {
	Id        int         `json:"id"        orm:"id"         ` //
	UserId    int64       `json:"userId"    orm:"user_id"    ` //
	RoleId    int64       `json:"roleId"    orm:"role_id"    ` //
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" ` //
}
