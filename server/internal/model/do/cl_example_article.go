// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// ClExampleArticle is the golang structure of table cl_example_article for DAO operations like Where/Data.
type ClExampleArticle struct {
	g.Meta    `orm:"table:cl_example_article, do:true"`
	Id        any         //
	Title     any         //
	Category  any         //
	Status    any         //
	Author    any         //
	Content   any         //
	CreatedAt *gtime.Time //
	UpdatedAt *gtime.Time //
	DeletedAt *gtime.Time //
}
