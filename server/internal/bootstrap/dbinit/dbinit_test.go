package dbinit

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"

	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"
)

func setupSQLite(t *testing.T) context.Context {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "clavis-test.db")
	adapter, ok := g.Cfg().GetAdapter().(*gcfg.AdapterFile)
	if !ok {
		t.Fatalf("unexpected config adapter type %T", g.Cfg().GetAdapter())
	}
	content := fmt.Sprintf("database:\n  default:\n    link: \"sqlite::@file(%s)\"\n", filepath.ToSlash(dbPath))
	// 注：GoFrame v2.10 的 AdapterFile.SetContent 不返回 error；按语句调用可兼容不同版本签名。
	adapter.SetContent(content)
	return context.Background()
}

func TestRunTwiceIsIdempotent(t *testing.T) {
	ctx := setupSQLite(t)
	if err := Run(ctx); err != nil {
		t.Fatalf("first Run error = %v", err)
	}
	if err := Run(ctx); err != nil {
		t.Fatalf("second Run error = %v", err)
	}
	rows, err := g.DB().GetAll(ctx, "SELECT name FROM sqlite_master WHERE type = 'table' AND name LIKE 'cl_%' ORDER BY name")
	if err != nil {
		t.Fatalf("list tables: %v", err)
	}
	if len(rows) != 10 {
		t.Fatalf("cl_* tables = %d, want 10 (%v)", len(rows), rows)
	}
}

func TestSplitStatements(t *testing.T) {
	script := "-- comment\nCREATE TABLE a (id INT);\n\nCREATE INDEX IF NOT EXISTS idx_a ON a (id);\n"
	stmts := SplitStatements(script)
	if len(stmts) != 2 {
		t.Fatalf("statements = %d, want 2: %v", len(stmts), stmts)
	}
	if stmts[0] != "CREATE TABLE a (id INT)" || stmts[1] != "CREATE INDEX IF NOT EXISTS idx_a ON a (id)" {
		t.Fatalf("unexpected statements: %q", stmts)
	}
}

func TestUnsupportedDriver(t *testing.T) {
	adapter, ok := g.Cfg().GetAdapter().(*gcfg.AdapterFile)
	if !ok {
		t.Fatalf("unexpected config adapter type %T", g.Cfg().GetAdapter())
	}
	adapter.SetContent("database:\n  default:\n    link: \"postgres::@file(test)\"\n")
	if err := Run(context.Background()); err == nil {
		t.Fatal("Run() want error for unsupported driver, got nil")
	}
}
