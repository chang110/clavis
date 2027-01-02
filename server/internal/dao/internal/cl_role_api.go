// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ClRoleApiDao is the data access object for the table cl_role_api.
type ClRoleApiDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  ClRoleApiColumns   // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// ClRoleApiColumns defines and stores column names for the table cl_role_api.
type ClRoleApiColumns struct {
	Id        string //
	RoleId    string //
	ApiId     string //
	CreatedAt string //
}

// clRoleApiColumns holds the columns for the table cl_role_api.
var clRoleApiColumns = ClRoleApiColumns{
	Id:        "id",
	RoleId:    "role_id",
	ApiId:     "api_id",
	CreatedAt: "created_at",
}

// NewClRoleApiDao creates and returns a new DAO object for table data access.
func NewClRoleApiDao(handlers ...gdb.ModelHandler) *ClRoleApiDao {
	return &ClRoleApiDao{
		group:    "default",
		table:    "cl_role_api",
		columns:  clRoleApiColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *ClRoleApiDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *ClRoleApiDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *ClRoleApiDao) Columns() ClRoleApiColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *ClRoleApiDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *ClRoleApiDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *ClRoleApiDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
