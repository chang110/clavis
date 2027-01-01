// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// ClMenu is the golang structure for table cl_menu.
type ClMenu struct {
	Id               int         `json:"id"               orm:"id"                ` //
	ParentId         int64       `json:"parentId"         orm:"parent_id"         ` //
	Type             string      `json:"type"             orm:"type"              ` //
	Name             string      `json:"name"             orm:"name"              ` //
	Path             string      `json:"path"             orm:"path"              ` //
	Component        string      `json:"component"        orm:"component"         ` //
	Redirect         string      `json:"redirect"         orm:"redirect"          ` //
	Icon             string      `json:"icon"             orm:"icon"              ` //
	OrderNo          int         `json:"orderNo"          orm:"order_no"          ` //
	Permission       string      `json:"permission"       orm:"permission"        ` //
	Status           int         `json:"status"           orm:"status"            ` //
	Hidden           int         `json:"hidden"           orm:"hidden"            ` //
	KeepAlive        int         `json:"keepAlive"        orm:"keep_alive"        ` //
	AffixTab         int         `json:"affixTab"         orm:"affix_tab"         ` //
	ForbiddenVisible int         `json:"forbiddenVisible" orm:"forbidden_visible" ` //
	CreatedAt        *gtime.Time `json:"createdAt"        orm:"created_at"        ` //
	UpdatedAt        *gtime.Time `json:"updatedAt"        orm:"updated_at"        ` //
}
