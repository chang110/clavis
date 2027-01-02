// Package seed 提供 db:init 使用的模块化、幂等种子数据框架。
//
// 约定（详见 docs/database.md 与 docs/extension.md）：
//   - 每个模块一个 seed_<module>.go 文件，导出 Seed<Module>(ctx context.Context) error（如 SeedSystem）；
//     在下方 All 有序清单登记 {Name: "system", Seed: SeedSystem}，db:init 按清单顺序执行。
//   - 所有 seed 必须幂等：按唯一键（code / name / method+path / username）判断是否已存在，存在则跳过；
//     禁止依赖固定自增 ID，父子关系用 name/code 查询得到真实 ID。
//   - seed 只写业务初始数据（角色、菜单、按钮权限、字典、示例数据）；表结构在 manifest/sql；
//     seed_<module>.go 中出现的权限码必须同步 docs/permissions.md。
//   - 阶段 3 起在 All 中按模块顺序登记种子；新增模块种子时必须保证可重复执行。
package seed

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
)

// Module 是一个可执行的模块种子。
type Module struct {
	Name string
	Seed func(ctx context.Context) error
}

// All 是有序的模块种子清单；db:init 按顺序执行，遇错停止。
var All = []Module{
	{Name: "system", Seed: SeedSystem},
	{Name: "example", Seed: SeedExample},
}

// Run 依次执行 All 中的种子；任一失败立即返回并包装模块名。重复执行必须无副作用（各 seed 负责幂等）。
func Run(ctx context.Context) error {
	for _, m := range All {
		if m.Seed == nil {
			continue
		}
		if err := m.Seed(ctx); err != nil {
			return gerror.Wrapf(err, "执行种子模块 %s 失败", m.Name)
		}
	}
	return nil
}
