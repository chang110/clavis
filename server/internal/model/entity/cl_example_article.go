// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// ClExampleArticle is the golang structure for table cl_example_article.
type ClExampleArticle struct {
	Id        int         `json:"id"        orm:"id"         ` //
	Title     string      `json:"title"     orm:"title"      ` //
	Category  string      `json:"category"  orm:"category"   ` //
	Status    int         `json:"status"    orm:"status"     ` //
	Author    string      `json:"author"    orm:"author"     ` //
	Content   string      `json:"content"   orm:"content"    ` //
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" ` //
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" ` //
	DeletedAt *gtime.Time `json:"deletedAt" orm:"deleted_at" ` //
}
