// Package dbinit 实现 db:init 的数据库初始化：按当前数据库驱动执行 DDL，再运行模块种子。
//
// 约定（详见 docs/database.md 与 docs/development.md）：
//   - DDL 来源是嵌入的 manifest/sql/<driver>.sql（sqlfs）；只支持 mysql / sqlite（由 database.default.link 前缀判断）。
//   - 执行顺序：DDL 全部语句 → seed.Run(ctx)。DDL 的 CREATE TABLE IF NOT EXISTS 与 seed 幂等保证可重复执行。
//   - 失败必须返回错误并由命令非零退出；MySQL DDL 会自动提交，无法整体回滚，修复后幂等重跑即可。
//   - 业务模块种子不写在这里：在 internal/bootstrap/seed/seed_<module>.go 定义并登记到 seed.All。
package dbinit

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	"github.com/chang110/clavis/internal/bootstrap/seed"
	"github.com/chang110/clavis/internal/config"
	sqlfs "github.com/chang110/clavis/manifest/sql"
)

// Run 执行当前驱动对应的 DDL，然后按顺序执行所有已登记的种子模块。
func Run(ctx context.Context) error {
	if err := config.ApplyEnvOverrides(ctx); err != nil {
		return err
	}
	driver, err := driverName(ctx)
	if err != nil {
		return err
	}
	content, err := sqlfs.Get(driver)
	if err != nil {
		return gerror.Wrap(err, "读取 DDL 失败")
	}
	stmts := SplitStatements(string(content))
	for i, stmt := range stmts {
		if _, err := g.DB().Exec(ctx, stmt); err != nil {
			return gerror.Wrapf(err, "执行 %s DDL 第 %d 条失败", driver, i+1)
		}
	}
	g.Log().Infof(ctx, "DDL 执行完成：driver=%s statements=%d", driver, len(stmts))
	return seed.Run(ctx)
}

func driverName(ctx context.Context) (string, error) {
	v, err := g.Cfg().Get(ctx, "database.default.link")
	if err != nil {
		return "", gerror.Wrap(err, "读取 database.default.link 失败")
	}
	link := strings.TrimSpace(v.String())
	driver := strings.ToLower(strings.TrimSpace(strings.SplitN(link, ":", 2)[0]))
	switch driver {
	case "mysql", "sqlite":
		return driver, nil
	default:
		return "", gerror.Newf("不支持的数据库驱动 %q（database.default.link 需以 mysql: 或 sqlite: 开头）", driver)
	}
}
