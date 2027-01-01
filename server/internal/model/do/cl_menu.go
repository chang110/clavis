// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// ClMenu is the golang structure of table cl_menu for DAO operations like Where/Data.
type ClMenu struct {
	g.Meta           `orm:"table:cl_menu, do:true"`
	Id               any         //
	ParentId         any         //
	Type             any         //
	Name             any         //
	Path             any         //
	Component        any         //
	Redirect         any         //
	Icon             any         //
	OrderNo          any         //
	Permission       any         //
	Status           any         //
	Hidden           any         //
	KeepAlive        any         //
	AffixTab         any         //
	ForbiddenVisible any         //
	CreatedAt        *gtime.Time //
	UpdatedAt        *gtime.Time //
}
