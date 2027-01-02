// Package main 是 Clavis 后端进程入口。
//
// 约定（详见 docs/development.md）：
//   - 只负责注册数据库驱动并启动 internal/cmd.Main；业务与命令实现放 internal/cmd。
//   - 增加/调整子命令（默认 main、db:init）同步 internal/cmd/cmd.go 与 docs/development.md。
package main

import (
	_ "github.com/chang110/clavis/internal/logic"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"

	"github.com/gogf/gf/v2/os/gctx"

	"github.com/chang110/clavis/internal/cmd"
)

func main() {
	cmd.Main.Run(gctx.GetInitCtx())
}
