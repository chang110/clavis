// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// ClDictData is the golang structure for table cl_dict_data.
type ClDictData struct {
	Id        int         `json:"id"        orm:"id"         ` //
	TypeCode  string      `json:"typeCode"  orm:"type_code"  ` //
	Label     string      `json:"label"     orm:"label"      ` //
	Value     string      `json:"value"     orm:"value"      ` //
	Sort      int         `json:"sort"      orm:"sort"       ` //
	Status    int         `json:"status"    orm:"status"     ` //
	Remark    string      `json:"remark"    orm:"remark"     ` //
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" ` //
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" ` //
}
