// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// ClRoleApi is the golang structure for table cl_role_api.
type ClRoleApi struct {
	Id        int         `json:"id"        orm:"id"         ` //
	RoleId    int64       `json:"roleId"    orm:"role_id"    ` //
	ApiId     int64       `json:"apiId"     orm:"api_id"     ` //
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" ` //
}
