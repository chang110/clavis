// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ClMenuDao is the data access object for the table cl_menu.
type ClMenuDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  ClMenuColumns      // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// ClMenuColumns defines and stores column names for the table cl_menu.
type ClMenuColumns struct {
	Id               string //
	ParentId         string //
	Type             string //
	Name             string //
	Path             string //
	Component        string //
	Redirect         string //
	Icon             string //
	OrderNo          string //
	Permission       string //
	Status           string //
	Hidden           string //
	KeepAlive        string //
	AffixTab         string //
	ForbiddenVisible string //
	CreatedAt        string //
	UpdatedAt        string //
}

// clMenuColumns holds the columns for the table cl_menu.
var clMenuColumns = ClMenuColumns{
	Id:               "id",
	ParentId:         "parent_id",
	Type:             "type",
	Name:             "name",
	Path:             "path",
	Component:        "component",
	Redirect:         "redirect",
	Icon:             "icon",
	OrderNo:          "order_no",
	Permission:       "permission",
	Status:           "status",
	Hidden:           "hidden",
	KeepAlive:        "keep_alive",
	AffixTab:         "affix_tab",
	ForbiddenVisible: "forbidden_visible",
	CreatedAt:        "created_at",
	UpdatedAt:        "updated_at",
}

// NewClMenuDao creates and returns a new DAO object for table data access.
func NewClMenuDao(handlers ...gdb.ModelHandler) *ClMenuDao {
	return &ClMenuDao{
		group:    "default",
		table:    "cl_menu",
		columns:  clMenuColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *ClMenuDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *ClMenuDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *ClMenuDao) Columns() ClMenuColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *ClMenuDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *ClMenuDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rolls back the transaction and returns the error if function f returns a non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note: Do not commit or roll back the transaction in function f,
// as it is automatically handled by this function.
func (dao *ClMenuDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
