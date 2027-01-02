// Package cmd 提供 Clavis 后端的进程入口、子命令装配与 HTTP 服务启动。
//
// 约定（详见 docs/development.md）：
//   - Main 为默认命令（启动 HTTP 服务）；db:init 为数据库初始化子命令（DDL + 种子，幂等）。
//   - 子命令清单或行为变更时同步 docs/development.md 与 Makefile 的 server-* 目标。
//   - 子命令实现分别放在 server.go / dbinit 包，不要在本文件写业务逻辑。
package cmd

import (
	"context"

	"github.com/gogf/gf/v2/os/gcmd"

	"github.com/chang110/clavis/internal/bootstrap/dbinit"
)

// Main 是 Clavis 后端的根命令。
var Main = &gcmd.Command{
	Name:        "main",
	Usage:       "main [db:init]",
	Brief:       "Clavis HTTP 服务",
	Description: "不传子命令启动 HTTP 服务；db:init 初始化数据库（DDL + 种子，幂等）。",
	Func: func(ctx context.Context, parser *gcmd.Parser) error {
		return runServer(ctx)
	},
}

func init() {
	if err := Main.AddCommand(&gcmd.Command{
		Name:  "db:init",
		Usage: "db:init",
		Brief: "初始化数据库（DDL + 种子，幂等）",
		Func: func(ctx context.Context, parser *gcmd.Parser) error {
			return dbinit.Run(ctx)
		},
	}); err != nil {
		panic(err)
	}
}
