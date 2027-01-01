package middleware

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"
)

// TestMain 为本包所有测试指定独立的临时 SQLite 数据库，避免污染开发数据库或因单例配置缓存导致用例互相影响。
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "clavis-middleware-test-*")
	if err != nil {
		panic(err)
	}
	link := fmt.Sprintf("sqlite::@file(%s)", filepath.ToSlash(filepath.Join(dir, "middleware-test.db")))
	if adapter, ok := g.Cfg().GetAdapter().(*gcfg.AdapterFile); ok {
		adapter.SetContent(fmt.Sprintf("database:\n  default:\n    link: %q\n", link))
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}
