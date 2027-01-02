// Package sqlfs 将初始化 DDL 嵌入二进制，保证 db:init 不依赖运行时工作目录。
//
// 约定（详见 docs/database.md）：
//   - 只做嵌入，不写逻辑；修改 mysql.sql / sqlite.sql 后无需改本文件。
//   - DDL 只含建表语句；种子数据在 internal/bootstrap/seed。
package sqlfs

import (
	"embed"
	"fmt"
)

//go:embed mysql.sql sqlite.sql
var Files embed.FS

// Get 按驱动名返回对应 DDL 文件内容（driver 为 mysql 或 sqlite）。
func Get(driver string) ([]byte, error) {
	switch driver {
	case "mysql", "sqlite":
		return Files.ReadFile(driver + ".sql")
	default:
		return nil, fmt.Errorf("unsupported database driver: %s", driver)
	}
}
