// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ClApiDao is the data access object for the table cl_api.
type ClApiDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  ClApiColumns       // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// ClApiColumns defines and stores column names for the table cl_api.
type ClApiColumns struct {
	Id        string //
	Name      string //
	Method    string //
	Path      string //
	Group     string //
	Remark    string //
	CreatedAt string //
	UpdatedAt string //
}

// clApiColumns holds the columns for the table cl_api.
var clApiColumns = ClApiColumns{
	Id:        "id",
	Name:      "name",
	Method:    "method",
	Path:      "path",
	Group:     "group",
	Remark:    "remark",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
}

// NewClApiDao creates and returns a new DAO object for table data access.
func NewClApiDao(handlers ...gdb.ModelHandler) *ClApiDao {
	return &ClApiDao{
		group:    "default",
		table:    "cl_api",
		columns:  clApiColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *ClApiDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *ClApiDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *ClApiDao) Columns() ClApiColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *ClApiDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *ClApiDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *ClApiDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
