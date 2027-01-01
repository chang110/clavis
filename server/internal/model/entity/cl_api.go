// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// ClApi is the golang structure for table cl_api.
type ClApi struct {
	Id        int         `json:"id"        orm:"id"         ` //
	Name      string      `json:"name"      orm:"name"       ` //
	Method    string      `json:"method"    orm:"method"     ` //
	Path      string      `json:"path"      orm:"path"       ` //
	Group     string      `json:"group"     orm:"group"      ` //
	Remark    string      `json:"remark"    orm:"remark"     ` //
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" ` //
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" ` //
}
