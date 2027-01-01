package middleware

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"

	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"

	"github.com/chang110/clavis/internal/bootstrap/dbinit"
	"github.com/chang110/clavis/internal/consts"
	"github.com/chang110/clavis/internal/model"
)

func setupPermissionDB(t *testing.T) context.Context {
	t.Helper()
	adapter, ok := g.Cfg().GetAdapter().(*gcfg.AdapterFile)
	if !ok {
		t.Fatalf("unexpected config adapter type %T", g.Cfg().GetAdapter())
	}
	link := fmt.Sprintf("sqlite::@file(%s)", filepath.ToSlash(filepath.Join(t.TempDir(), "permission-test.db")))
	adapter.SetContent(fmt.Sprintf("database:\n  default:\n    link: %q\n", link))
	ctx := context.Background()
	if err := dbinit.Run(ctx); err != nil {
		t.Fatalf("init db: %v", err)
	}
	apiID, err := g.DB().Model("cl_api").Ctx(ctx).Data(g.Map{
		"name": "用户列表", "method": "GET", "path": "/api/v1/system/users", "group": "system",
	}).InsertAndGetId()
	if err != nil {
		t.Fatalf("insert api: %v", err)
	}
	adminID, err := g.DB().Model("cl_role").Ctx(ctx).Data(g.Map{"code": "admin", "name": "管理员", "status": 1}).InsertAndGetId()
	if err != nil {
		t.Fatalf("insert admin role: %v", err)
	}
	if _, err := g.DB().Model("cl_role_api").Ctx(ctx).Data(g.Map{"role_id": adminID, "api_id": apiID}).Insert(); err != nil {
		t.Fatalf("bind admin api: %v", err)
	}
	disabledID, err := g.DB().Model("cl_role").Ctx(ctx).Data(g.Map{"code": "disabled", "name": "禁用角色", "status": 0}).InsertAndGetId()
	if err != nil {
		t.Fatalf("insert disabled role: %v", err)
	}
	if _, err := g.DB().Model("cl_role_api").Ctx(ctx).Data(g.Map{"role_id": disabledID, "api_id": apiID}).Insert(); err != nil {
		t.Fatalf("bind disabled api: %v", err)
	}
	return ctx
}

func TestCheckPermission(t *testing.T) {
	ctx := setupPermissionDB(t)
	cases := []struct {
		name   string
		user   *model.ContextUser
		method string
		route  string
		want   bool
	}{
		{"super_admin bypass", &model.ContextUser{Roles: []string{consts.RoleSuperAdmin}}, "GET", "/api/v1/system/users", true},
		{"unregistered api only requires login", &model.ContextUser{Roles: []string{"admin"}}, "GET", "/api/v1/not-registered", true},
		{"registered api bound role allowed", &model.ContextUser{Roles: []string{"admin"}}, "GET", "/api/v1/system/users", true},
		{"registered api unbound role denied", &model.ContextUser{Roles: []string{"user"}}, "GET", "/api/v1/system/users", false},
		{"registered api no roles denied", &model.ContextUser{}, "GET", "/api/v1/system/users", false},
		{"registered api disabled role denied", &model.ContextUser{Roles: []string{"disabled"}}, "GET", "/api/v1/system/users", false},
		{"other method not registered only requires login", &model.ContextUser{Roles: []string{"admin"}}, "POST", "/api/v1/system/users", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := checkPermission(ctx, c.user, c.method, c.route)
			if err != nil {
				t.Fatalf("checkPermission error = %v", err)
			}
			if got != c.want {
				t.Fatalf("checkPermission = %v, want %v", got, c.want)
			}
		})
	}
}
