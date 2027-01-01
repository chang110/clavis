// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// ClUser is the golang structure for table cl_user.
type ClUser struct {
	Id        int         `json:"id"        orm:"id"         ` //
	Username  string      `json:"username"  orm:"username"   ` //
	Password  string      `json:"password"  orm:"password"   ` //
	Nickname  string      `json:"nickname"  orm:"nickname"   ` //
	Avatar    string      `json:"avatar"    orm:"avatar"     ` //
	Email     string      `json:"email"     orm:"email"      ` //
	Phone     string      `json:"phone"     orm:"phone"      ` //
	Status    int         `json:"status"    orm:"status"     ` //
	Remark    string      `json:"remark"    orm:"remark"     ` //
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" ` //
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" ` //
	DeletedAt *gtime.Time `json:"deletedAt" orm:"deleted_at" ` //
}
