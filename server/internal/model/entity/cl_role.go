// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// ClRole is the golang structure for table cl_role.
type ClRole struct {
	Id        int         `json:"id"        orm:"id"         ` //
	Code      string      `json:"code"      orm:"code"       ` //
	Name      string      `json:"name"      orm:"name"       ` //
	Sort      int         `json:"sort"      orm:"sort"       ` //
	Status    int         `json:"status"    orm:"status"     ` //
	Remark    string      `json:"remark"    orm:"remark"     ` //
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" ` //
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" ` //
}
